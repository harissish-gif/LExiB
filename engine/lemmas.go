package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

// LemmaForm is an actual compatible result, not a generated paradigm. Offsets
// refer to the unchanged, complete ordering of the original lexical matches.
type LemmaForm struct {
	Form             string         `json:"form"`
	Phonetic         string         `json:"phonetic"`
	Analysis         string         `json:"analysis"`
	Sources          []string       `json:"sources"`
	PartsOfSpeech    []string       `json:"partsOfSpeech"`
	Score            float64        `json:"score"`
	MatchCount       int            `json:"matchCount"`
	FirstMatchOffset int            `json:"firstMatchOffset"`
	MatchOffsets     []int          `json:"matchOffsets"`
	RecoveryIDs      []string       `json:"recoveryIds,omitempty"`
	RecoveryPaths    []RecoveryPath `json:"recoveryPaths,omitempty"`
}

type LemmaGroup struct {
	ID               string           `json:"id"`
	Lemma            string           `json:"lemma"`
	LemmaKey         string           `json:"lemmaKey"`
	LemmaKnown       bool             `json:"lemmaKnown"`
	EntryIDs         []string         `json:"entryIds"`
	EntryReferences  []EntryReference `json:"entryReferences"`
	Sources          []string         `json:"sources"`
	PartsOfSpeech    []string         `json:"partsOfSpeech"`
	Forms            []LemmaForm      `json:"forms"`
	MatchCount       int              `json:"matchCount"`
	FormCount        int              `json:"formCount"`
	FirstMatchOffset int              `json:"firstMatchOffset"`
	Etymology        LemmaEtymology   `json:"etymology"`
	RecoveryIDs      []string         `json:"recoveryIds,omitempty"`
}

// Dictionary identity is authoritative. Accent-stripped headings are not
// identity keys: numbered homonyms and independent Hesychius entries must
// remain separate even when their displayed headwords are identical.
func lemmaIdentity(match Match) string {
	if match.LemmaKey != "" {
		return "key:" + match.LemmaKey
	}
	ids := uniqueStrings(append([]string{}, match.EntryIDs...))
	sort.Strings(ids)
	if len(ids) > 0 {
		identity, _ := json.Marshal([]any{match.Lemma, ids})
		return "entries:" + string(identity)
	}
	sources := uniqueStrings(append(append([]string{}, match.Sources...), match.Source))
	sort.Strings(sources)
	identity := []any{match.Lemma, sources}
	if strings.TrimSpace(match.Lemma) == "" {
		// Unknown lemmas are not one shared lemma for all unmatched identities.
		identity = append(identity, match.Form)
	}
	raw, _ := json.Marshal(identity)
	return "unresolved:" + string(raw)
}

func (e *Engine) groupLemmas(matches []Match) []LemmaGroup {
	groups := []LemmaGroup{}
	positions := map[string]int{}
	forms := []map[string]int{}
	analyses := []map[string]map[string]bool{}
	for offset, match := range matches {
		key := lemmaIdentity(match)
		position, exists := positions[key]
		if !exists {
			position = len(groups)
			positions[key] = position
			sum := sha256.Sum256([]byte(key))
			groups = append(groups, LemmaGroup{
				ID: "lemma-" + hex.EncodeToString(sum[:]), Lemma: match.Lemma,
				LemmaKey: match.LemmaKey, LemmaKnown: strings.TrimSpace(match.Lemma) != "",
				EntryIDs: []string{}, EntryReferences: []EntryReference{}, Sources: []string{},
				PartsOfSpeech: []string{}, Forms: []LemmaForm{}, FirstMatchOffset: offset,
			})
			forms = append(forms, map[string]int{})
			analyses = append(analyses, map[string]map[string]bool{})
		}
		group := &groups[position]
		group.MatchCount++
		group.EntryIDs = uniqueStrings(append(group.EntryIDs, match.EntryIDs...))
		group.EntryReferences = mergeEntryReferences(group.EntryReferences, match.EntryReferences)
		group.Sources = uniqueStrings(append(group.Sources, match.Sources...))
		group.PartsOfSpeech = uniqueStrings(append(group.PartsOfSpeech, match.PartsOfSpeech...))
		if len(match.RecoveryIDs) > 0 {
			group.RecoveryIDs = uniqueStrings(append(group.RecoveryIDs, match.RecoveryIDs...))
		}
		formPosition, seen := forms[position][match.Form]
		if !seen {
			formPosition = len(group.Forms)
			forms[position][match.Form] = formPosition
			analyses[position][match.Form] = map[string]bool{}
			group.Forms = append(group.Forms, LemmaForm{
				Form: match.Form, Phonetic: match.Phonetic, Sources: []string{},
				PartsOfSpeech: []string{}, Score: match.Score, FirstMatchOffset: offset,
			})
		}
		form := &group.Forms[formPosition]
		form.MatchCount++
		form.MatchOffsets = append(form.MatchOffsets, offset)
		form.Sources = uniqueStrings(append(form.Sources, match.Sources...))
		form.PartsOfSpeech = uniqueStrings(append(form.PartsOfSpeech, match.PartsOfSpeech...))
		if len(match.RecoveryIDs) > 0 {
			form.RecoveryIDs = uniqueStrings(append(form.RecoveryIDs, match.RecoveryIDs...))
			form.RecoveryPaths = mergeRecoveryPaths(form.RecoveryPaths, match.RecoveryPaths)
		}
		if match.Score < form.Score {
			form.Score = match.Score
		}
		if match.Analysis != "" && !analyses[position][match.Form][match.Analysis] {
			if form.Analysis != "" {
				form.Analysis += "; "
			}
			form.Analysis += match.Analysis
			analyses[position][match.Form][match.Analysis] = true
		}
	}
	for i := range groups {
		group := &groups[i]
		group.FormCount = len(group.Forms)
		group.Etymology = e.lemmaBeekes.Resolve(group.Lemma, group.LemmaKey, group.EntryIDs)
	}
	return groups
}

// Load once before publishing the engine to concurrent HTTP handlers.
func (e *Engine) LoadLemmaBeekes(compressed, reviewed []byte) error {
	index, err := NewLemmaBeekes(compressed, reviewed)
	if err != nil {
		return err
	}
	e.lemmaBeekes = index
	e.data.Meta["beekes"] = index.Metadata()
	e.data.Meta["lemmaGroupingVersion"] = "2026-12-07"
	return nil
}

func (e *Engine) LemmaBeekesEntry(id string) (BeekesArticle, bool) {
	if e.lemmaBeekes == nil {
		return BeekesArticle{}, false
	}
	return e.lemmaBeekes.Entry(id)
}
