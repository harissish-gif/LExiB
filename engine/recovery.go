package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// RecoveryPath identifies the completed written spelling which yielded this
// exact lexical match. Rules and Score belong to that spelling, not to another
// completion which happens to yield the same form. InsertionPositions contains
// the single explicitly marked position; unknown-position search is unsupported.
// The existing matcher returns its best rule trace for each spelling/form pair;
// recovery preserves all of those traces without changing the matcher.
type RecoveryPath struct {
	RecoveryID         string  `json:"recoveryId"`
	Transliteration    string  `json:"transliteration"`
	InsertedSign       Sign    `json:"insertedSign"`
	InsertionPositions []int   `json:"insertionPositions"`
	Rules              []Rule  `json:"rules"`
	Score              float64 `json:"score"`
}

type RecoveryOmission struct {
	Sign   Sign   `json:"sign"`
	Reason string `json:"reason"`
}

// Coverage describes exactly the canonical registry signs tested, including
// explicit omissions. Aliases never create additional candidates; no CV values
// or phonemes are manufactured to fill the missing written sign.
type RecoveryCoverage struct {
	ActiveSignCount       int                `json:"activeSignCount"`
	StandardSignCount     int                `json:"standardSignCount"`
	ExperimentalSignCount int                `json:"experimentalSignCount"`
	Experimental          bool               `json:"experimental"`
	ActiveSignIDs         []string           `json:"activeSignIds"`
	OmittedSigns          []RecoveryOmission `json:"omittedSigns"`
}

// Work sums the actual full-word checks across distinct completed spellings.
// It deliberately includes a candidate again when another spelling checks it.
// DeduplicatedMatches/Lemmas describe the union after those repeated checks.
// MatchPaths counts spelling/form pairs, retaining the marked position inside
// each path. SegmentWork is separate, as in normal analysis.
type RecoveryStatistics struct {
	RawInsertionRoutes   int                `json:"rawInsertionRoutes"`
	UniqueCompletions    int                `json:"uniqueCompletions"`
	ProcessedCompletions int                `json:"processedCompletions"`
	CompletedCompletions int                `json:"completedCompletions"`
	PartialCompletions   int                `json:"partialCompletions"`
	BlockedCompletions   int                `json:"blockedCompletions"`
	CancelledCompletions int                `json:"cancelledCompletions"`
	PendingCompletions   int                `json:"pendingCompletions"`
	MatchingCompletions  int                `json:"matchingCompletions"`
	MatchPaths           int                `json:"matchPaths"`
	DeduplicatedMatches  int                `json:"deduplicatedMatches"`
	DeduplicatedLemmas   int                `json:"deduplicatedLemmas"`
	Work                 WordStatistics     `json:"work"`
	SegmentWork          AnalysisStatistics `json:"segmentWork"`
}

type RecoveryCompletion struct {
	ID                 string         `json:"id"`
	Transliteration    string         `json:"transliteration"`
	InsertedSign       Sign           `json:"insertedSign"`
	InsertionPositions []int          `json:"insertionPositions"`
	Status             string         `json:"status"`
	TotalMatches       int            `json:"totalMatches"`
	TotalLemmas        int            `json:"totalLemmas"`
	Statistics         WordStatistics `json:"statistics"`
	Tokens             []Sign         `json:"tokens"`
	Diagram            Diagram        `json:"diagram"`
	Warnings           []string       `json:"warnings"`
	Segments           []WordResult   `json:"segments,omitempty"`
}

type RecoveryResult struct {
	Mode         string               `json:"mode"`
	Status       string               `json:"status"`
	MissingSigns int                  `json:"missingSigns"`
	Coverage     RecoveryCoverage     `json:"coverage"`
	Statistics   RecoveryStatistics   `json:"statistics"`
	Completions  []RecoveryCompletion `json:"completions"`
}

// RequestUsesRecovery lets HTTP callers select a cache without implementing a
// second, potentially divergent parser. A trailing uncertainty mark such as
// ka? does not select recovery; a stand-alone ? does.
func RequestUsesRecovery(req AnalyzeRequest) bool {
	if strings.EqualFold(strings.TrimSpace(req.Options.MissingSignMode), "known") {
		return true
	}
	for _, word := range splitWords(req.Input) {
		if hasMissingSign(word) {
			return true
		}
	}
	return false
}

// PaginateRecoveryResult obtains an ordinary page from an immutable complete
// result. It also reproduces normal words and their clitic pages in a mixed
// request. Completion-owned clitic hypotheses intentionally stay complete.
func PaginateRecoveryResult(full AnalyzeResult, opts Options) AnalyzeResult {
	if opts.Limit <= 0 {
		opts.Limit = 100
	}
	if opts.Limit > 500 {
		opts.Limit = 500
	}
	if opts.Offset < 0 {
		opts.Offset = 0
	}
	out := full
	out.Words = append([]WordResult{}, full.Words...)
	out.Statistics = AnalysisStatistics{}
	for i := range out.Words {
		pageCachedWord(&out.Words[i], opts)
		out.Statistics.add(out.Words[i].Statistics)
	}
	return out
}

func pageCachedWord(word *WordResult, opts Options) {
	if word.Recovery != nil {
		pageRecoveryWord(word, opts.Limit, opts.Offset)
		return
	}
	if word.Statistics.Status == "blocked" || word.Statistics.Status == "empty" {
		return
	}
	// Retain the explicitly documented qe clitic interpretation, which the
	// original segment analysis presents independently of lexical pagination.
	cliticPhonetics := word.Phonetics
	pageRecoveryWord(word, opts.Limit, opts.Offset)
	populateExactPhonetics(word, opts.Experimental)
	if word.Label == "Possible clitic" && word.Transliteration == "qe" {
		word.Phonetics = cliticPhonetics
	}
	if len(word.Segments) > 0 {
		word.Segments = append([]WordResult{}, word.Segments...)
		opts.Offset = 0
		for i := range word.Segments {
			pageCachedWord(&word.Segments[i], opts)
		}
	}
}

func populateExactPhonetics(word *WordResult, experimental bool) {
	word.Phonetics = []Phonetic{}
	// Source examples remain separately attributed hypotheses, not fabricated hits.
	if ex, ok := documentExamples[word.Transliteration]; ok {
		word.Phonetics = append(word.Phonetics, Phonetic{Phonetic: displayPhonemes(ex.Phones), Greek: greekFromPhonemes(ex.Phones), Rules: exampleRules(ex.Rules), Note: "Retained example from the project documents, with Greek equivalents according to the revised table. This is an unaccented hypothesis; lexical attestation and meaning are checked separately.", Kind: "documented"})
	}
	seen := map[string]bool{}
	for _, phonetic := range word.Phonetics {
		seen[phonetic.Phonetic] = true
	}
	for _, match := range word.Matches {
		if len(word.Phonetics) >= 12 {
			break
		}
		if seen[match.Phonetic] {
			continue
		}
		seen[match.Phonetic] = true
		word.Phonetics = append(word.Phonetics, Phonetic{Phonetic: match.Phonetic, Greek: match.Form, Rules: match.Rules, Note: "Phonetic rendering of a dictionary form compatible with the implemented rules. Not a historical identification.", Kind: "lexicon"})
	}
	if len(word.Phonetics) == 0 {
		word.Phonetics = literalReadings(word.Tokens, experimental)
		for i := range word.Phonetics {
			word.Phonetics[i].Kind = "literal"
		}
	}
}

func hasMissingSign(word string) bool {
	if !strings.Contains(word, "?") {
		return false
	}
	tokens, _ := parseWord(word)
	for _, token := range tokens {
		if token.ID == "?" {
			return true
		}
	}
	return false
}

func recoverySigns(experimental bool) ([]Sign, RecoveryCoverage) {
	active := []Sign{}
	coverage := RecoveryCoverage{Experimental: experimental, ActiveSignIDs: []string{}, OmittedSigns: []RecoveryOmission{}}
	seen := map[string]bool{}
	for _, sign := range Signs() {
		if seen[sign.ID] {
			continue
		}
		seen[sign.ID] = true
		if sign.Category == "basic" || sign.Category == "additional" {
			coverage.StandardSignCount++
		} else if experimental && supportedHypothesis(sign.ID) {
			coverage.ExperimentalSignCount++
		} else {
			reason := "No sufficiently established phonetic value in the current analyzer."
			if supportedHypothesis(sign.ID) {
				reason = "The supported hypothetical value is tested only when experimental mode is active."
			}
			coverage.OmittedSigns = append(coverage.OmittedSigns, RecoveryOmission{Sign: sign, Reason: reason})
			continue
		}
		active = append(active, sign)
		coverage.ActiveSignIDs = append(coverage.ActiveSignIDs, sign.ID)
	}
	coverage.ActiveSignCount = len(active)
	return active, coverage
}

func (e *Engine) recoverMissingSign(ctx context.Context, word string, opts Options, mode string, allowSegments bool) WordResult {
	out := emptyWord(word)
	out.PartOfSpeech = normalizePOSSelection(opts.PartOfSpeech)
	out.Tokens, out.Warnings = parseWord(word)
	gapPosition := -1
	gapCount := 0
	for i, token := range out.Tokens {
		if token.ID == "?" {
			gapCount++
			gapPosition = i
			out.Tokens[i] = Sign{ID: "?", Label: "?", Category: "missing", Values: []string{}, Note: "One missing written sign at the specified position."}
		}
	}
	// An isolated placeholder is meaningful input, not an unrecognized sign.
	warnings := []string{}
	for _, warning := range out.Warnings {
		if warning != "Unrecognized element: ?. It is not automatically completed." {
			warnings = append(warnings, warning)
		}
	}
	out.Warnings = warnings
	out.Transliteration = strings.Join(tokenLabels(out.Tokens), "-")
	out.Diagram = buildDiagram(out.Tokens, opts.Experimental)
	if mode == "none" && gapCount > 0 {
		mode = "known"
	}
	signs, coverage := recoverySigns(opts.Experimental)
	recovery := &RecoveryResult{Mode: mode, MissingSigns: 1, Coverage: coverage, Completions: []RecoveryCompletion{}}
	out.Recovery = recovery
	block := func(message string) WordResult {
		recovery.Status = "blocked"
		recovery.Statistics.Work.Status = "blocked"
		out.Statistics.Status = "blocked"
		out.Warnings = append(out.Warnings, message)
		return out
	}
	if mode == "unknown" {
		return block("Only a known position of a missing sign is supported. Mark exactly one isolated ?, e.g. a-?-ta, and select known position.")
	}
	if mode != "known" {
		return block("Invalid missing-sign mode. Only none or known is permitted; mark the position with one isolated ?.")
	}
	if mode == "known" && gapCount != 1 {
		return block("Known position requires exactly one isolated ? sign, e.g. a-?-ta. Multiple gaps are not permitted.")
	}
	preserved := make([]Sign, 0, len(out.Tokens))
	for _, sign := range out.Tokens {
		if sign.ID == "?" {
			continue
		}
		registered, ok := resolveSign(sign.ID)
		if !ok || (registered.Category == "unknown" && (!opts.Experimental || !supportedHypothesis(registered.ID))) {
			return block("Surviving sign " + sign.ID + " has no active, sufficiently established phonetic value. Restoring one sign does not correct other uncertain or invalid positions.")
		}
		preserved = append(preserved, registered)
	}
	if len(preserved)+1 > 24 {
		return block("Restoration would exceed the 24 written signs per word limit. No search is performed.")
	}
	positions := []int{gapPosition}
	recovery.Statistics.RawInsertionRoutes = len(positions) * len(signs)
	identities := map[string]int{}
	for _, position := range positions {
		for _, sign := range signs {
			tokens := make([]Sign, 0, len(preserved)+1)
			tokens = append(tokens, preserved[:position]...)
			tokens = append(tokens, sign)
			tokens = append(tokens, preserved[position:]...)
			ids := make([]string, len(tokens))
			for i := range tokens {
				ids[i] = tokens[i].ID
			}
			key := strings.Join(ids, "\x00")
			if index, exists := identities[key]; exists {
				completion := &recovery.Completions[index]
				completion.InsertionPositions = append(completion.InsertionPositions, position+1)
				continue
			}
			identities[key] = len(recovery.Completions)
			sum := sha256.Sum256([]byte(key))
			recovery.Completions = append(recovery.Completions, RecoveryCompletion{
				ID: "recovery-" + hex.EncodeToString(sum[:]), Transliteration: strings.Join(tokenLabels(tokens), "-"),
				InsertedSign: sign, InsertionPositions: []int{position + 1}, Status: "pending",
				Tokens: tokens, Diagram: buildDiagram(tokens, opts.Experimental), Warnings: []string{}, Statistics: WordStatistics{Status: "pending"},
			})
		}
	}
	recovery.Statistics.UniqueCompletions = len(recovery.Completions)
	// The public page size never limits a completion or its lemma/segment view.
	// At most one merged lexical match exists per original form/lemma row.
	fullOptions := opts
	fullOptions.MissingSignMode = "none"
	fullOptions.PartOfSpeech = out.PartOfSpeech
	fullOptions.Offset = 0
	fullOptions.Limit = len(e.data.Forms) + 1
	matches := []Match{}
	for i := range recovery.Completions {
		if ctx.Err() != nil {
			break
		}
		completion := &recovery.Completions[i]
		result := e.analyzeExactWordContext(ctx, completion.Transliteration, fullOptions, allowSegments)
		completion.Status = result.Statistics.Status
		completion.Statistics = result.Statistics
		completion.TotalMatches = result.TotalMatches
		completion.TotalLemmas = result.TotalLemmas
		completion.Diagram = result.Diagram
		completion.Warnings = result.Warnings
		recovery.Statistics.ProcessedCompletions++
		switch completion.Status {
		case "complete":
			recovery.Statistics.CompletedCompletions++
		case "partial":
			recovery.Statistics.PartialCompletions++
		case "blocked":
			recovery.Statistics.BlockedCompletions++
		case "cancelled":
			recovery.Statistics.CancelledCompletions++
		}
		addRecoveryWork(&recovery.Statistics.Work, result.Statistics)
		if result.TotalMatches > 0 {
			recovery.Statistics.MatchingCompletions++
		}
		for j := range result.Matches {
			attachRecoveryPath(&result.Matches[j], completion)
		}
		matches = append(matches, result.Matches...)
		for j := range result.DoubtfulMatches {
			attachRecoveryPath(&result.DoubtfulMatches[j], completion)
		}
		out.DoubtfulMatches = append(out.DoubtfulMatches, result.DoubtfulMatches...)
		for j := range result.Segments {
			segment := &result.Segments[j]
			for k := range segment.Matches {
				attachRecoveryPath(&segment.Matches[k], completion)
			}
			for k := range segment.DoubtfulMatches {
				attachRecoveryPath(&segment.DoubtfulMatches[k], completion)
			}
			segment.LemmaGroups = e.groupLemmas(segment.Matches)
			recovery.Statistics.SegmentWork.add(segment.Statistics)
		}
		completion.Segments = result.Segments
	}
	recovery.Statistics.PendingCompletions = recovery.Statistics.UniqueCompletions - recovery.Statistics.ProcessedCompletions
	recovery.Status = "complete"
	if ctx.Err() != nil || recovery.Statistics.CancelledCompletions > 0 {
		recovery.Status = "cancelled"
		out.Warnings = append(out.Warnings, "Restoration cancelled. Only completed checks are retained; the search is incomplete.")
	} else if recovery.Statistics.PartialCompletions > 0 || recovery.Statistics.BlockedCompletions > 0 || recovery.Statistics.PendingCompletions > 0 {
		recovery.Status = "partial"
		out.Warnings = append(out.Warnings, "At least one completed spelling was not fully checked. Results are partial.")
	}
	matches = mergeMatches(matches)
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score < matches[j].Score
		}
		if matches[i].Form != matches[j].Form {
			return matches[i].Form < matches[j].Form
		}
		if matches[i].Lemma != matches[j].Lemma {
			return matches[i].Lemma < matches[j].Lemma
		}
		return matches[i].LemmaKey < matches[j].LemmaKey
	})
	out.TotalMatches = len(matches)
	out.MatchedPhonetics = matchedPhoneticIndex(matches)
	out.LemmaGroups = e.groupLemmas(matches)
	out.TotalLemmas = len(out.LemmaGroups)
	recovery.Statistics.DeduplicatedMatches = out.TotalMatches
	recovery.Statistics.DeduplicatedLemmas = out.TotalLemmas
	recovery.Statistics.Work.Status = recovery.Status
	out.Statistics = recovery.Statistics.Work
	out.DoubtfulMatches = mergeMatches(out.DoubtfulMatches)
	out.Statistics.DoubtfulEntries = len(out.DoubtfulMatches)
	matchedWords := map[string]bool{}
	matchedPhones := map[string]bool{}
	for _, match := range matches {
		matchedWords[match.Form] = true
		matchedPhones[match.Phonetic] = true
		recovery.Statistics.MatchPaths += len(match.RecoveryPaths)
	}
	out.Statistics.MatchedWords = len(matchedWords)
	out.Statistics.MatchedForms = len(matchedPhones)
	out.Statistics.MatchedEntries = len(matches)
	out.Matches = matches
	pageRecoveryWord(&out, opts.Limit, opts.Offset)
	out.Warnings = append(out.Warnings, fmt.Sprintf("Exactly one missing written sign is tested using %d active canonical sign identifiers. Spelling compatibility does not confirm historical restoration.", coverage.ActiveSignCount))
	if out.TotalMatches == 0 && recovery.Status == "complete" {
		out.Warnings = append(out.Warnings, "No compatible complete form was found in the checked restorations. Separate clitic hypotheses remain with the restoration that produced them.")
	}
	return out
}

func attachRecoveryPath(match *Match, completion *RecoveryCompletion) {
	match.RecoveryIDs = []string{completion.ID}
	match.RecoveryPaths = []RecoveryPath{{
		RecoveryID: completion.ID, Transliteration: completion.Transliteration,
		InsertedSign: completion.InsertedSign, InsertionPositions: append([]int{}, completion.InsertionPositions...),
		Rules: append([]Rule{}, match.Rules...), Score: match.Score,
	}}
}

func mergeRecoveryPaths(first, second []RecoveryPath) []RecoveryPath {
	if len(first) == 0 && len(second) == 0 {
		return nil
	}
	result := append([]RecoveryPath{}, first...)
	seen := map[string]bool{}
	for _, path := range first {
		raw, _ := json.Marshal(path)
		seen[string(raw)] = true
	}
	for _, path := range second {
		raw, _ := json.Marshal(path)
		if !seen[string(raw)] {
			result = append(result, path)
			seen[string(raw)] = true
		}
	}
	return result
}

func addRecoveryWork(total *WordStatistics, word WordStatistics) {
	total.SearchKeys += word.SearchKeys
	total.ComputedForms += word.ComputedForms
	total.CheckedWords += word.CheckedWords
	total.CheckedEntries += word.CheckedEntries
	total.MatchedForms += word.MatchedForms
	total.MatchedWords += word.MatchedWords
	total.MatchedEntries += word.MatchedEntries
	total.DoubtfulEntries += word.DoubtfulEntries
	total.DisplayedEntries += word.DisplayedEntries
	total.CandidateEntries += word.CandidateEntries
	total.ExcludedEntries += word.ExcludedEntries
	total.UnclassifiedEntries += word.UnclassifiedEntries
}

func pageRecoveryWord(word *WordResult, limit, offset int) {
	if limit <= 0 {
		limit = 100
	}
	start := offset
	if start < 0 {
		start = 0
	}
	if start > len(word.Matches) {
		start = len(word.Matches)
	}
	end := len(word.Matches)
	if limit < end-start {
		end = start + limit
	}
	word.MatchOffset = start
	word.NextOffset = end
	word.HasMore = end < len(word.Matches)
	word.Truncated = start > 0 || word.HasMore
	word.Matches = word.Matches[start:end]
	word.Statistics.DisplayedEntries = len(word.Matches)
	word.Phonetics = []Phonetic{}
	seen := map[string]bool{}
	for _, match := range word.Matches {
		if len(word.Phonetics) == 12 {
			break
		}
		if seen[match.Phonetic] {
			continue
		}
		seen[match.Phonetic] = true
		word.Phonetics = append(word.Phonetics, Phonetic{Phonetic: match.Phonetic, Greek: match.Form, Rules: match.Rules, Note: "Compatible lexical form from restorations; the exact spelling and its check are retained in the restoration paths.", Kind: "lexicon"})
	}
}
