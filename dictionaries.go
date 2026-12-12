package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Lookup alone may ignore outer editorial wrappers. Internal characters and
// the displayed source form remain unchanged; phonetic indexing always uses
// the unmodified form and therefore still rejects marked/uncertain spellings.
func normalizeHesychiusLookup(value string) string {
	value = strings.TrimFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("*†[]<>⟨⟩", r)
	})
	return normalizeGreek(value)
}

// Decode records individually: the primary dictionary expands to hundreds of
// MB, so decoding its complete root object would retain an unnecessary copy.
func decodeLexicon(compressed []byte, supplemental bool) (dataFile, error) {
	data := dataFile{Meta: map[string]any{}}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return data, fmt.Errorf("dictionaries: %w", err)
	}
	defer r.Close()
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return data, fmt.Errorf("invalid dictionary package")
	}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return data, err
		}
		switch name {
		case "meta":
			if err := dec.Decode(&data.Meta); err != nil {
				return data, err
			}
		case "entries":
			if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
				return data, fmt.Errorf("invalid entry table")
			}
			n, countKey := 116500, "lsjEntries"
			if supplemental {
				n, countKey = 0, "hesychiusEntries"
			}
			if v, ok := data.Meta[countKey].(float64); ok && v >= 0 && v <= 2000000 {
				n = int(v)
			}
			data.Entries = make([]EntryRecord, 0, n)
			for dec.More() {
				var entry EntryRecord
				if err := dec.Decode(&entry); err != nil {
					return data, err
				}
				data.Entries = append(data.Entries, entry)
			}
			if tok, err := dec.Token(); err != nil || tok != json.Delim(']') {
				return data, fmt.Errorf("invalid end of entry table")
			}
		case "forms":
			if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
				return data, fmt.Errorf("invalid form table")
			}
			n, countKey := 1150000, "morpheusForms"
			if supplemental {
				n, countKey = 0, "hesychiusForms"
			}
			if v, ok := data.Meta[countKey].(float64); ok && v >= 0 && v <= 4000000 {
				n = int(v)
				if !supplemental {
					n += len(data.Entries)
				}
			}
			data.Forms = make([]FormRecord, 0, n)
			for dec.More() {
				var form FormRecord
				if err := dec.Decode(&form); err != nil {
					return data, err
				}
				data.Forms = append(data.Forms, form)
			}
			if tok, err := dec.Token(); err != nil || tok != json.Delim(']') {
				return data, fmt.Errorf("invalid end of form table")
			}
		default:
			var discard json.RawMessage
			if err := dec.Decode(&discard); err != nil {
				return data, err
			}
		}
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return data, fmt.Errorf("invalid end of dictionary package")
	}
	if _, err := dec.Token(); err != io.EOF {
		return data, fmt.Errorf("extra content after dictionaries")
	}
	if data.Meta == nil {
		data.Meta = map[string]any{}
	}
	if len(data.Entries) == 0 || len(data.Forms) == 0 {
		return data, fmt.Errorf("package does not contain complete dictionaries")
	}
	return data, nil
}

func loadEngineData(primary, supplement []byte, posPackages [][]byte) (*Engine, error) {
	e := &Engine{entries: map[string]int{}, index: map[string][]uint32{}}
	var err error
	e.posLexicon, err = loadPOSLexicon(posPackages...)
	if err != nil {
		return nil, err
	}
	e.data, err = decodeLexicon(primary, false)
	if err != nil {
		return nil, err
	}
	for i := range e.data.Entries {
		entry := &e.data.Entries[i]
		if entry.Source == "" {
			entry.Source = "LSJ"
		}
		if entry.Source != "LSJ" || strings.HasPrefix(entry.ID, "hesychius:") || strings.HasPrefix(entry.Key, "hesychius:") {
			return nil, fmt.Errorf("invalid source of base entry: %s", entry.ID)
		}
		if err := e.registerEntry(i); err != nil {
			return nil, err
		}
		// Only the primary LSJ entries require automatic headword forms. The
		// supplement supplies its own forms, including lookup-only headwords.
		e.data.Forms = append(e.data.Forms, FormRecord{Form: entry.Headword, Lemma: entry.Headword, Key: entry.Key, Source: entry.Source, Analysis: "LSJ headword", EntryIDs: []string{entry.ID}})
	}
	if err := e.validateFormLinks(e.data.Forms, false); err != nil {
		return nil, err
	}
	// Apply audited lexical exclusions only after validating the source links.
	kept := e.data.Forms[:0]
	removed := 0
	for _, form := range e.data.Forms {
		if rejectedLexicalLink(form) {
			removed++
			continue
		}
		kept = append(kept, form)
	}
	clear(e.data.Forms[len(kept):])
	e.data.Forms = kept
	e.data.Meta["morpheusReviewedExclusions"] = removed
	if len(supplement) == 0 {
		return e, nil
	}
	additional, err := decodeLexicon(supplement, true)
	if err != nil {
		return nil, fmt.Errorf("Hesychius: %w", err)
	}
	for _, entry := range additional.Entries {
		// Translate descriptive reference labels, never the source headword or text.
		entry.Reference = strings.NewReplacer("ψηφιακή μεταγραφή", "digital transcription", "εγγραφή", "entry").Replace(entry.Reference)
		if entry.Source != "Hesychius" || !strings.HasPrefix(entry.ID, "hesychius:") || entry.Key != entry.ID {
			return nil, fmt.Errorf("invalid Hesychius entry identity: %s", entry.ID)
		}
		e.data.Entries = append(e.data.Entries, entry)
		if err := e.registerEntry(len(e.data.Entries) - 1); err != nil {
			return nil, err
		}
	}
	if err := e.validateFormLinks(additional.Forms, true); err != nil {
		return nil, err
	}
	// Validate the full source package first, then apply source preference
	// before POS classification, phonetic indexing, searching or pagination.
	// Original entries remain registered for direct provenance lookup.
	excluded := lsjPriorityExclusions(e.data.Entries, additional.Entries)
	excludedForms := 0
	for _, form := range additional.Forms {
		// Validated supplemental keys identify their linked source entry.
		if excluded[form.Key] {
			excludedForms++
			continue
		}
		form.Analysis = strings.NewReplacer("Λήμμα Ησυχίου", "Hesychius headword", "Η πηγή δεν περιλαμβάνει ερμηνεία για αυτή την εγγραφή.", "The source gives no gloss for this entry.").Replace(form.Analysis)
		e.data.Forms = append(e.data.Forms, form)
	}
	// Supplement metadata may not overwrite the primary dictionary's counts,
	// version or provenance. Distinguish source totals from available records.
	for key, value := range additional.Meta {
		if strings.HasPrefix(key, "hesychius") {
			e.data.Meta[key] = value
		}
	}
	if e.data.Meta["hesychiusEdition"] == "Γλώσσαι — ψηφιακή μεταγραφή Βικιθήκης (24 γράμματα, συγκεκριμένες αναθεωρήσεις)" {
		e.data.Meta["hesychiusEdition"] = "Glossai — Wikisource digital transcription (24 letters, recorded revisions)"
	}
	e.data.Meta["hesychiusEntries"] = len(additional.Entries)
	e.data.Meta["hesychiusForms"] = len(additional.Forms)
	e.data.Meta["hesychiusExcludedByLSJEntries"] = len(excluded)
	e.data.Meta["hesychiusExcludedByLSJForms"] = excludedForms
	e.data.Meta["hesychiusAvailableEntries"] = len(additional.Entries) - len(excluded)
	e.data.Meta["hesychiusAvailableForms"] = len(additional.Forms) - excludedForms
	if sources, ok := additional.Meta["sources"].([]any); ok {
		for _, item := range sources {
			if src, ok := item.(map[string]any); ok && src["name"] == "Ἡσύχιος — Γλώσσαι, ψηφιακή μεταγραφή Βικιθήκης" {
				src["name"] = "Hesychius — Glossai (Wikisource digital transcription)"
				src["note"] = "24 sections with recorded revisions. No specific print critical edition is claimed. 14 entries lack a gloss in the transcription."
			}
		}
		primarySources, _ := e.data.Meta["sources"].([]any)
		e.data.Meta["sources"] = append(primarySources, sources...)
	}
	return e, nil
}

func (e *Engine) registerEntry(index int) error {
	entry := e.data.Entries[index]
	if entry.ID == "" || entry.Key == "" || strings.TrimSpace(entry.Headword) == "" {
		return fmt.Errorf("incomplete dictionary entry identity: %s", entry.ID)
	}
	if _, exists := e.entries[entry.ID]; exists {
		return fmt.Errorf("duplicate entry identifier: %s", entry.ID)
	}
	e.entries[entry.ID] = index
	e.posLexicon.entryKeys[entry.ID] = entry.Key
	return nil
}

func (e *Engine) validateFormLinks(forms []FormRecord, supplemental bool) error {
	for _, form := range forms {
		if supplemental {
			if form.Source != "Hesychius" || !strings.HasPrefix(form.Key, "hesychius:") || len(form.EntryIDs) == 0 {
				return fmt.Errorf("invalid Hesychius lexical record: %s", form.Key)
			}
		} else if form.Source == "Hesychius" || strings.HasPrefix(form.Key, "hesychius:") {
			return fmt.Errorf("Hesychius record in base package: %s", form.Key)
		}
		for _, id := range form.EntryIDs {
			index, exists := e.entries[id]
			if !exists {
				return fmt.Errorf("link to nonexistent entry: %s", id)
			}
			entry := e.data.Entries[index]
			if supplemental {
				if entry.Source != "Hesychius" || entry.Key != form.Key {
					return fmt.Errorf("incorrect Hesychius link ownership: %s", id)
				}
			} else if entry.Source != "LSJ" {
				return fmt.Errorf("incorrect base lexical link source: %s", id)
			}
		}
	}
	return nil
}
