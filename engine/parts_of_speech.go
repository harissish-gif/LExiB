package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"strings"
)

type posMask uint8

const (
	posNominal posMask = 1 << iota
	posVerb
	posOther
	posAdverb
	posConjunction
	posPreposition
)

const posSupported = posNominal | posVerb | posAdverb | posConjunction | posPreposition
const posFunction = posOther | posAdverb | posConjunction | posPreposition

type posLexicon struct {
	lemmas     map[string]posMask
	entries    map[string]posMask
	entryKeys  map[string]string
	entryMorph map[string]posMask
}

// POS packages contain independently derived, source-attributed grammatical
// metadata. They do not change the original LSJ text or Morpheus analyses.
func loadPOSLexicon(packages ...[]byte) (*posLexicon, error) {
	p := &posLexicon{lemmas: map[string]posMask{}, entries: map[string]posMask{}, entryKeys: map[string]string{}, entryMorph: map[string]posMask{}}
	for _, compressed := range packages {
		r, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			return nil, fmt.Errorf("grammatical categories: %w", err)
		}
		var data struct {
			Lemmas  map[string][]string `json:"lemmas"`
			Entries map[string][]string `json:"entries"`
		}
		err = json.NewDecoder(r).Decode(&data)
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("grammatical categories: %w", err)
		}
		for key, labels := range data.Lemmas {
			p.lemmas[key] |= parsePOSLabels(labels)
		}
		for id, labels := range data.Entries {
			p.entries[id] |= parsePOSLabels(labels)
		}
	}
	return p, nil
}

func parsePOSLabels(labels []string) posMask {
	var result posMask
	for _, label := range labels {
		switch label {
		case "nominal":
			result |= posNominal
		case "verb":
			result |= posVerb
		case "other":
			result |= posOther
		case "adverb":
			result |= posAdverb
		case "conjunction":
			result |= posConjunction
		case "preposition":
			result |= posPreposition
		}
	}
	return result
}

func posLabels(mask posMask) []string {
	result := []string{}
	for _, item := range []struct {
		bit   posMask
		label string
	}{{posNominal, "nominal"}, {posVerb, "verb"}, {posAdverb, "adverb"}, {posConjunction, "conjunction"}, {posPreposition, "preposition"}, {posOther, "other"}} {
		if mask&item.bit != 0 {
			result = append(result, item.label)
		}
	}
	return result
}

func normalizePOSSelection(value string) string {
	switch value {
	case "nominal", "verb", "both", "adverb", "conjunction", "preposition", "all_supported", "all":
		return value
	case "":
		// Keep the pre-filter API contract for existing integrations. The UI
		// always explicitly sends one of the supported category selections.
		return "all"
	default:
		return "both"
	}
}

func selectedPOSMask(selection string) posMask {
	switch selection {
	case "nominal":
		return posNominal
	case "verb":
		return posVerb
	case "adverb":
		return posAdverb
	case "conjunction":
		return posConjunction
	case "preposition":
		return posPreposition
	case "both":
		return posNominal | posVerb
	case "all_supported":
		return posSupported
	case "all", "":
		return ^posMask(0)
	default:
		return posNominal | posVerb
	}
}

func selectedPOS(mask posMask, selection string) bool {
	// Legacy unfiltered API requests include unknown entries; the UI's union
	// includes only categories that can be supported by source evidence.
	return selection == "all" || selection == "" || mask&selectedPOSMask(selection) != 0
}

// Only diacritic differences may identify variants of an already linked lemma.
// Keep capitalization markers, homograph digits, diaeresis and compound syntax:
// a dictionary link may otherwise refer to a different word or just its base.
func posLemmaVariantKey(key string) string {
	var result strings.Builder
	for _, r := range key {
		switch r {
		case '/', '\\', '=', '(', ')', '_', '^':
			continue
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func (e *Engine) posEntryMatchesLemma(f FormRecord, id string) bool {
	key := e.posLexicon.entryKeys[id]
	if f.Key == "" || key == "" {
		return false
	}
	// This also preserves each LSJ entry's own metadata without relying on a
	// Morpheus spelling or on a displayed form that may be inflected.
	if f.Key == key {
		return true
	}
	if posLemmaVariantKey(f.Key) != posLemmaVariantKey(key) {
		return false
	}
	entryIndex, ok := e.entries[id]
	if !ok {
		return false
	}
	lemma := normalizeGreek(f.Lemma)
	return lemma != "" && lemma == normalizeGreek(e.data.Entries[entryIndex].Headword)
}

func (e *Engine) posHints(f FormRecord) posMask {
	if e.posLexicon == nil {
		return 0
	}
	p := e.posLexicon
	// Preserve accents, quantity, capitalization markers and homograph digits.
	// Do not transfer a different lemma's grammatical category by spelling.
	morph := p.lemmas[f.Key]
	var lsj posMask
	var linkedMorph posMask
	for _, id := range f.EntryIDs {
		if !e.posEntryMatchesLemma(f, id) {
			continue
		}
		lsj |= p.entries[id]
		linkedMorph |= p.lemmas[p.entryKeys[id]]
		linkedMorph |= p.entryMorph[id]
	}
	if morph == 0 {
		morph = linkedMorph
	}
	// A source that explicitly identifies a function word must not acquire a
	// nominal category solely from the other source's declension description.
	// Preserve specific function-word evidence from either source; a generic
	// particle/pronoun label must not erase a documented adverb/conjunction/prep.
	if lsj != 0 && lsj&(posNominal|posVerb) == 0 || morph != 0 && morph&(posNominal|posVerb) == 0 {
		return (morph | lsj) & posFunction
	}
	return morph | lsj
}

// Some LSJ headwords have an accent/orthographic variant as the Morpheus lemma
// (e.g. ai)=klon / a)/iklon). Reuse an existing unambiguous source link only when
// both Greek lemma spellings agree after normalizing diacritics. Inflected forms,
// compound base links and ambiguous multiple-entry links do not qualify.
func (e *Engine) linkMorpheusPOS() {
	seen := map[string]bool{}
	for _, f := range e.data.Forms {
		if f.Source != "Morpheus" || len(f.EntryIDs) != 1 {
			continue
		}
		id := f.EntryIDs[0]
		kind := e.posLexicon.lemmas[f.Key]
		if kind == 0 || e.posLexicon.entries[id] != 0 || !e.posEntryMatchesLemma(f, id) {
			continue
		}
		pair := f.Key + "\x00" + id
		if seen[pair] {
			continue
		}
		seen[pair] = true
		entryIndex, ok := e.entries[id]
		if ok && normalizeGreek(f.Lemma) == normalizeGreek(e.data.Entries[entryIndex].Headword) {
			e.posLexicon.entryMorph[id] |= kind
		}
	}
}

func analysisTokens(analysis string) map[string]bool {
	tokens := map[string]bool{}
	for _, value := range strings.FieldsFunc(strings.ToLower(analysis), func(r rune) bool { return r < 'a' || r > 'z' }) {
		tokens[value] = true
	}
	return tokens
}

func anyPOSToken(tokens map[string]bool, options ...string) bool {
	for _, token := range options {
		if tokens[token] {
			return true
		}
	}
	return false
}

func classifyPOSClause(analysis string, hints posMask) posMask {
	t := analysisTokens(analysis)
	// A participle has case/gender too. Explicit verbal morphology takes
	// precedence, so it remains a verb when the user requests only verbs.
	if anyPOSToken(t, "ind", "subj", "opt", "imperat", "inf", "part", "verb") {
		return posVerb
	}
	var functionKind posMask
	if anyPOSToken(t, "adverb", "adverbial", "adv") {
		functionKind |= posAdverb
	}
	if anyPOSToken(t, "conj", "conjunction") {
		functionKind |= posConjunction
	}
	if anyPOSToken(t, "prep", "preposition") {
		functionKind |= posPreposition
	}
	if anyPOSToken(t, "particle", "connect", "exclam", "numeral", "alphabetic", "pron", "pronoun", "article") {
		functionKind |= posOther
	}
	if functionKind != 0 {
		return functionKind
	}
	if anyPOSToken(t, "noun", "adj", "adjective", "subst") {
		return posNominal
	}
	if hints != 0 && hints&(posNominal|posVerb) == 0 {
		return hints
	}
	if anyPOSToken(t, "nom", "voc", "acc", "gen", "dat") {
		// Case and gender alone also describe pronouns/articles. Require
		// actual nominal-lemma metadata instead of guessing from the ending.
		if hints&posNominal != 0 {
			return posNominal
		}
		return 0
	}
	return hints
}

func (e *Engine) classifyFormPOS(f FormRecord) posMask {
	// The bundled Hesychius transcription does not supply structured POS.
	// Neither its gloss nor incidental Latin words establish morphology.
	if f.Source == "Hesychius" {
		return 0
	}
	hints := e.posHints(f)
	if f.Source == "LSJ" {
		return hints
	}
	var result posMask
	for _, clause := range strings.Split(f.Analysis, ";") {
		result |= classifyPOSClause(clause, hints)
	}
	return result
}

func (e *Engine) formPOS(id int) posMask {
	if id < len(e.partsOfSpeech) {
		return e.partsOfSpeech[id]
	}
	return e.classifyFormPOS(e.data.Forms[id])
}

func (e *Engine) selectAnalysisPOS(f FormRecord, selection string) (string, posMask) {
	if f.Source == "Hesychius" {
		return f.Analysis, 0
	}
	if selection == "all" {
		return f.Analysis, e.classifyFormPOS(f)
	}
	hints := e.posHints(f)
	allowed := selectedPOSMask(selection)
	if f.Source == "LSJ" {
		return f.Analysis, hints & allowed
	}
	clauses := []string{}
	var mask posMask
	for _, clause := range strings.Split(f.Analysis, ";") {
		kind := classifyPOSClause(clause, hints)
		if selectedPOS(kind, selection) {
			clauses = append(clauses, strings.TrimSpace(clause))
			mask |= kind
		}
	}
	return strings.Join(clauses, "; "), mask & allowed
}
