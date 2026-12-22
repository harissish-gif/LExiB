// Package engine implements the first three steps of the supplied Linear B algorithm.
// Lexical compatibility is checked by explicit spelling rules, never edit distance.
package engine

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

type EntryRecord struct {
	ID        string `json:"id"`
	Headword  string `json:"headword"`
	Key       string `json:"key"`
	Text      string `json:"text"`
	Source    string `json:"source"`
	Reference string `json:"reference,omitempty"`
	URL       string `json:"url,omitempty"`
}

// EntryReference retains the identity of each dictionary entry even when two
// pre-existing Morpheus/LSJ rows merge into one lexical match.
type EntryReference struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Headword  string `json:"headword"`
	Reference string `json:"reference,omitempty"`
}
type FormRecord struct {
	Form     string   `json:"form"`
	Lemma    string   `json:"lemma"`
	Key      string   `json:"key"`
	Analysis string   `json:"analysis"`
	Gloss    string   `json:"gloss"`
	Source   string   `json:"source"`
	EntryIDs []string `json:"entryIds"`
}
type dataFile struct {
	Meta    map[string]any `json:"meta"`
	Entries []EntryRecord  `json:"entries"`
	Forms   []FormRecord   `json:"forms"`
}
type Options struct {
	Limit           int    `json:"limit"`
	Offset          int    `json:"offset"`
	Experimental    bool   `json:"experimental"`
	Clitics         bool   `json:"clitics"`
	PartOfSpeech    string `json:"partOfSpeech"`
	MissingSignMode string `json:"missingSignMode"`
}
type AnalyzeRequest struct {
	Input   string  `json:"input"`
	Options Options `json:"options"`
}
type Rule struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}
type Phonetic struct {
	Phonetic string `json:"phonetic"`
	Greek    string `json:"greek"`
	Rules    []Rule `json:"rules"`
	Note     string `json:"note"`
	Kind     string `json:"kind"`
}

// MatchedPhonetic indexes all compatible lexical results before pagination.
// MatchCount counts merged form/lemma entries; GreekForms contains their unique
// original spellings. FirstMatchOffset is zero-based in the complete result set.
type MatchedPhonetic struct {
	Phonetic         string   `json:"phonetic"`
	GreekForms       []string `json:"greekForms"`
	MatchCount       int      `json:"matchCount"`
	FirstMatchOffset int      `json:"firstMatchOffset"`
}
type Match struct {
	Form               string           `json:"form"`
	Lemma              string           `json:"lemma"`
	LemmaKey           string           `json:"lemmaKey,omitempty"`
	Phonetic           string           `json:"phonetic"`
	Source             string           `json:"source"`
	Sources            []string         `json:"sources"`
	Analysis           string           `json:"analysis"`
	Gloss              string           `json:"gloss,omitempty"`
	EntryIDs           []string         `json:"entryIds"`
	EntryReferences    []EntryReference `json:"entryReferences"`
	Rules              []Rule           `json:"rules"`
	Score              float64          `json:"score"`
	Note               string           `json:"note,omitempty"`
	PartsOfSpeech      []string         `json:"partsOfSpeech"`
	MorphologyReview   string           `json:"morphologyReview,omitempty"`
	MorphologyEvidence string           `json:"morphologyEvidence,omitempty"`
	RecoveryIDs        []string         `json:"recoveryIds,omitempty"`
	RecoveryPaths      []RecoveryPath   `json:"recoveryPaths,omitempty"`
}
type WordResult struct {
	Input            string            `json:"input"`
	Label            string            `json:"label,omitempty"`
	Transliteration  string            `json:"transliteration"`
	Tokens           []Sign            `json:"tokens"`
	Warnings         []string          `json:"warnings"`
	Phonetics        []Phonetic        `json:"phonetics"`
	MatchedPhonetics []MatchedPhonetic `json:"matchedPhonetics"`
	LemmaGroups      []LemmaGroup      `json:"lemmaGroups"`
	TotalLemmas      int               `json:"totalLemmas"`
	Matches          []Match           `json:"matches"`
	TotalMatches     int               `json:"totalMatches"`
	DoubtfulMatches  []Match           `json:"doubtfulMatches,omitempty"`
	Truncated        bool              `json:"truncated"`
	MatchOffset      int               `json:"matchOffset"`
	NextOffset       int               `json:"nextOffset"`
	HasMore          bool              `json:"hasMore"`
	PartOfSpeech     string            `json:"partOfSpeech"`
	Segments         []WordResult      `json:"segments,omitempty"`
	Statistics       WordStatistics    `json:"statistics"`
	Diagram          Diagram           `json:"diagram"`
	Recovery         *RecoveryResult   `json:"recovery,omitempty"`
}
type AnalyzeResult struct {
	Words        []WordResult       `json:"words"`
	Warnings     []string           `json:"warnings"`
	ElapsedMs    int64              `json:"elapsedMs"`
	Statistics   AnalysisStatistics `json:"statistics"`
	PartOfSpeech string             `json:"partOfSpeech"`
	Cancelled    bool               `json:"cancelled,omitempty"`
}
type SearchResult struct {
	Results   []Match `json:"results"`
	Total     int     `json:"total"`
	Truncated bool    `json:"truncated"`
}
type Engine struct {
	data          dataFile
	entries       map[string]int
	index         map[string][]uint32
	phones        []string
	searchKeys    []string
	posLexicon    *posLexicon
	partsOfSpeech []posMask
	lemmaBeekes   *LemmaBeekes
}

// New loads the real bundled dictionaries. The phonetic/spelling index is immutable
// after startup, so several independent requests can safely read it concurrently.
func New(compressedJSON []byte, posPackages ...[]byte) (*Engine, error) {
	return NewWithSupplement(compressedJSON, nil, posPackages...)
}

// NewWithSupplement adds the separately attributed Hesychius transcription.
// Only supplemental headwords absent from the complete LSJ entry inventory
// enter results. Their editorially uncertain and multiword forms remain
// searchable without being forced into the matcher.
func NewWithSupplement(compressedJSON, supplementaryJSON []byte, posPackages ...[]byte) (*Engine, error) {
	e, err := loadEngineData(compressedJSON, supplementaryJSON, posPackages)
	if err != nil {
		return nil, err
	}
	e.linkMorpheusPOS()
	e.phones = make([]string, len(e.data.Forms))
	e.searchKeys = make([]string, len(e.data.Forms))
	e.partsOfSpeech = make([]posMask, len(e.data.Forms))
	posCounts := map[string]int{"nominal": 0, "verb": 0, "adverb": 0, "conjunction": 0, "preposition": 0, "other": 0, "unknown": 0}
	indexed := 0
	hesychiusIndexed := 0
	for i, f := range e.data.Forms {
		e.partsOfSpeech[i] = e.classifyFormPOS(f)
		labels := posLabels(e.partsOfSpeech[i])
		if len(labels) == 0 {
			posCounts["unknown"]++
		}
		for _, label := range labels {
			posCounts[label]++
		}
		e.searchKeys[i] = normalizeGreek(f.Form)
		if f.Source == "Hesychius" {
			e.searchKeys[i] = normalizeHesychiusLookup(f.Form)
		}
		phones, ok := greekPhonemes(f.Form)
		if !ok || len(phones) == 0 || len(phones) > 100 {
			continue
		}
		e.phones[i] = phones
		key := primaryKey(phones)
		if key == "" {
			continue
		}
		e.index[key] = append(e.index[key], uint32(i))
		// Rule 6 explicitly permits shorter spellings of final stop+s groups.
		if short := shortFinalKey(phones, key); short != "" && short != key {
			e.index[short] = append(e.index[short], uint32(i))
		}
		indexed++
		if f.Source == "Hesychius" {
			hesychiusIndexed++
		}
	}
	if forms, ok := e.data.Meta["hesychiusAvailableForms"].(int); ok {
		e.data.Meta["hesychiusIndexedForms"] = hesychiusIndexed
		e.data.Meta["hesychiusLookupOnlyForms"] = forms - hesychiusIndexed
	}
	e.data.Meta["indexedFormLemmaPairs"] = indexed
	e.data.Meta["spellingKeys"] = len(e.index)
	e.data.Meta["appVersion"] = "1.6.7-en-public"
	e.data.Meta["rulesRevision"] = "lexib-1.6.7-final-oi-greek-correspondences"
	e.data.Meta["partOfSpeechCounts"] = posCounts
	e.data.Meta["ruleSource"] = "LexiB_Complete 1.6.6(2).docx, final supplied revision: phonetic table and spelling rules"
	e.data.Meta["ruleSourceSHA256"] = "ee336d88c72ca2a394781db18d4b5dca0683ce07ae9526dc4b44b6e508064c47"
	e.data.Meta["scope"] = "The same first three steps: signs → transliteration → phonetic hypotheses and Greek dictionary comparison. Step 3 applies the Greek equivalents of the final supplied Word, including geminates, contextual nasal γ and word-final ωι. Steps 4 and 5, historical reconstruction and contextual semantic analysis, remain unimplemented."
	e.data.Meta["notes"] = []string{
		"LSJ: all entries from the 27 Perseus XML files are included, with the full text in plain format. Greek passages were converted from Beta Code to Unicode.",
		"Morphological screening: insufficiently documented initial-vowel changes and apparent changes at the start of nominal stems are presented separately. This is not full morphological verification. Reviewed corrections exclude only the two links ὠργᾷ → ἀργός A/B. Unambiguous links of the same lemma to LSJ are merged, preserving homonyms and morphological analyses.",
		"Morpheus: the actual precomputed Greek analysis table distributed with Diogenes is included. The productive analyzer is not run and not every theoretically possible form is covered.",
		"Matches test spelling compatibility, not historical identity or meaning. Comparative phonetics uses υ→u and aspirated stops φ→pʰ, θ→tʰ, χ→kʰ.",
		"Accents come from dictionaries. Unaccented Greek equivalents of phonetic hypotheses are not verified lemmas. The revised table permits w→ϝ/absence, j→∅ after i and j→ι after another vowel, ā→α/η and the specified Greek equivalents of q/z. Internal h is retained as ͱ in illustrative reconstructions.",
		"The 1.6.6 table gives ordinary a-quality signs a/ā/ai and ordinary e-quality signs e/ē/ei, without single-sign au/eu alternatives. Dedicated a₄ (au), explicitly written vowel sequences, and o/ō/oi/ou retain their separate values.",
		"The revised Greek correspondences explicitly include κκ, ττ, μμ, νν, ππ, λλ, ρρ and σσ; the existing geminate spelling check is retained. Nasal γ before γ/κ/χ/ξ corresponds to /ŋ/, without a general ν/γ equivalence. ου remains available in o-quality signs. ωι (also ῳ) is permitted implicitly only at the end of the complete word, with Y = ∅; the i of internal ωι must be represented explicitly, including the specified Greek output of a written j. Phonetic diagram values and Greek correspondences are shown separately.",
		"The wholly unwritten final position Y permits absence or r, n, s, ns, ks, ps, kʷs. Each final cluster is one alternative. The separate written-final-stop rule retains its requirement that the auxiliary vowel match the preceding actual vowel in quality.",
		"Segmented/compound lemma expressions are retained. Their LSJ link may concern the base word. Diogenes alphabetical proximity pointers are not treated as lemma matches.",
		"The revised general orthographic-strength rule, five cluster rules, supplementary rules and phonetic table are implemented. The hierarchy is stop > fricative > nasal > glide > liquid. Internal clusters permit omission only of a weaker first consonant; full spelling requires the first consonant to have equal or greater strength. Optional initial S applies only before p, b, pʰ, t, d, tʰ, k, g, kʰ, kʷ, gʷ, kʷʰ. Auxiliary i before j without agreement with the next vowel is not permitted. Identical geminates, final clusters and special signs retain their separate rules. Explicit /z/ is classified as a fricative only as a comparative phonetic symbol, not a historical identification of ζ. q environments are checked locally after auxiliary vowels are removed and before j/w loss; stem boundaries are not invented. Matches remain hypotheses of spelling compatibility.",
		"Uncertain values are enabled only in experimental mode. *19, *34, *47, *49 and *89 lack sufficiently established phonetic analyses. *92 has no separate Unicode character in the current table.",
		"Part-of-speech filtering uses Morpheus morphology and lexical categories and LSJ grammatical indications. It supports nouns/adjectives, verbs, adverbs, conjunctions and prepositions. Participles and infinitives count as verbal forms. All of the above is the union of these categories. Specific filters exclude unclassified records. No filter includes all records, including those without documented parts of speech.",
	}
	if len(supplementaryJSON) > 0 {
		e.data.Meta["notes"] = append(e.data.Meta["notes"].([]string),
			"Hesychius: the Wikisource Glossai transcription from recorded revisions of all 24 letters is included. The specific print edition is not documented in the transcription; it is not presented as identical to a modern critical edition.",
			"LSJ takes priority: Hesychius headwords already present anywhere in LSJ are excluded before analysis, dictionary search and counts. Comparison preserves accents, breathings, diaeresis and iota subscript; case, final sigma, equivalent Unicode forms and outer editorial marks are normalized. Morpheus inflected forms or gloss texts are not used to infer shared headwords.",
			"Additional Hesychius entries retain their source, gloss and independent identity. Without structured grammatical indications they remain unclassified and are examined with No filter. Dictionary search includes them independently of analyzer filters.",
			"Of the Hesychius headwords not in LSJ, multiword headwords and spellings with editorial marks or uncertain letters remain available in dictionary search. Marks are not removed to create phonetic matches. Original sources are retained intact.",
		)
	}
	return e, nil
}
func (e *Engine) Meta() any { return e.data.Meta }
func (e *Engine) Entry(id string) any {
	if i, ok := e.entries[id]; ok {
		return e.data.Entries[i]
	}
	return map[string]any{"error": "Entry not found.", "id": id}
}

func (e *Engine) Analyze(req AnalyzeRequest) any {
	return e.AnalyzeContext(context.Background(), req)
}

// AnalyzeContext applies the same lexical matcher as Analyze and permits a
// caller to cancel expensive recovery searches. An interrupted search is never
// reported as complete, even when it has already found compatible forms.
func (e *Engine) AnalyzeContext(ctx context.Context, req AnalyzeRequest) any {
	return e.analyzeContext(ctx, req, false)
}

// AnalyzeFullContext returns a complete, unpaginated lexical union for a
// bounded caller-owned cache. The caller must treat returned slices as read-only
// and use PaginateRecoveryResult to obtain an ordinary API page.
func (e *Engine) AnalyzeFullContext(ctx context.Context, req AnalyzeRequest) AnalyzeResult {
	return e.analyzeContext(ctx, req, true)
}

func (e *Engine) analyzeContext(ctx context.Context, req AnalyzeRequest, full bool) AnalyzeResult {
	start := time.Now()
	out := AnalyzeResult{Words: []WordResult{}, Warnings: []string{}}
	req.Options.PartOfSpeech = normalizePOSSelection(req.Options.PartOfSpeech)
	out.PartOfSpeech = req.Options.PartOfSpeech
	if req.Options.Limit <= 0 {
		req.Options.Limit = 100
	}
	if req.Options.Limit > 500 {
		req.Options.Limit = 500
	}
	if req.Options.Offset < 0 {
		req.Options.Offset = 0
	}
	if full {
		req.Options.Offset = 0
		req.Options.Limit = len(e.data.Forms) + 1
	}
	if len(req.Input) > 32000 {
		out.Warnings = append(out.Warnings, "Input exceeds 32,000 bytes. Divide the text into smaller sections.")
		return out
	}
	words := splitWords(req.Input)
	if len(words) > 100 {
		out.Warnings = append(out.Warnings, "The first 100 written words are analyzed. Analyze the remaining text separately.")
		words = words[:100]
	}
	for _, word := range words {
		result := e.analyzeWordContext(ctx, word, req.Options, true)
		out.Words = append(out.Words, result)
		out.Statistics.add(result.Statistics)
		if ctx.Err() != nil {
			out.Cancelled = true
			out.Warnings = append(out.Warnings, "Analysis cancelled. Results so far do not constitute a complete search.")
			break
		}
	}
	if len(words) == 0 {
		out.Warnings = append(out.Warnings, "Enter Linear B signs or transliteration, e.g. ti-ri-po.")
	}
	out.ElapsedMs = time.Since(start).Milliseconds()
	return out
}

func splitWords(input string) []string {
	input = strings.TrimPrefix(input, "\ufeff")
	input = strings.NewReplacer("–", "-", "—", "-", "−", "-", "‐", "-", "‑", "-", "\r", "\n").Replace(input)
	// Spaces adjacent to hyphens are formatting, not new word boundaries.
	for strings.Contains(input, " -") || strings.Contains(input, "- ") {
		input = strings.ReplaceAll(strings.ReplaceAll(input, " -", "-"), "- ", "-")
	}
	return strings.FieldsFunc(input, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(",;··|/𐄀𐄁", r) })
}
func parseWord(word string) ([]Sign, []string) {
	tokens := []Sign{}
	warnings := []string{}
	buffer := ""
	flush := func() {
		if buffer == "" {
			return
		}
		raw := buffer
		buffer = ""
		if s, ok := resolveSign(raw); ok {
			tokens = append(tokens, s)
		} else {
			tokens = append(tokens, Sign{ID: raw, Label: raw, Category: "unknown", Values: []string{}, Note: "Unrecognized input"})
			warnings = append(warnings, "Unrecognized element: "+raw+". It is not automatically completed.")
		}
	}
	for _, r := range word {
		if r >= 0x10000 && r <= 0x1007f {
			flush()
			if s, ok := resolveSign(string(r)); ok {
				tokens = append(tokens, s)
			} else {
				tokens = append(tokens, Sign{ID: string(r), Label: string(r), Category: "unknown", Values: []string{}, Note: "Unregistered sign"})
			}
			continue
		}
		if r == '-' {
			flush()
			continue
		}
		buffer += string(r)
	}
	flush()
	if strings.HasPrefix(word, "-") || strings.HasSuffix(word, "-") || strings.Contains(word, "--") {
		tokens = append(tokens, Sign{ID: "[…]", Label: "[…]", Category: "unknown", Values: []string{}, Note: "Gap or fragmentary edge of transliteration"})
		warnings = append(warnings, "A gap or fragmentary edge (hyphen without syllabogram) was detected. The full word is not automatically restored.")
	}
	return tokens, warnings
}
func tokenLabels(tokens []Sign) []string {
	out := make([]string, len(tokens))
	for i, s := range tokens {
		out[i] = s.Label
	}
	return out
}
func emptyWord(word string) WordResult {
	return WordResult{Input: word, Tokens: []Sign{}, Warnings: []string{}, Phonetics: []Phonetic{}, MatchedPhonetics: []MatchedPhonetic{}, LemmaGroups: []LemmaGroup{}, Matches: []Match{}, Statistics: WordStatistics{Status: "empty"}}
}

func (e *Engine) analyzeWord(word string, opts Options, allowSegments bool) WordResult {
	return e.analyzeWordContext(context.Background(), word, opts, allowSegments)
}

func (e *Engine) analyzeWordContext(ctx context.Context, word string, opts Options, allowSegments bool) WordResult {
	mode := strings.ToLower(strings.TrimSpace(opts.MissingSignMode))
	if mode == "" {
		mode = "none"
	}
	if mode != "none" || hasMissingSign(word) {
		return e.recoverMissingSign(ctx, word, opts, mode, allowSegments)
	}
	return e.analyzeExactWordContext(ctx, word, opts, allowSegments)
}

func (e *Engine) analyzeExactWordContext(ctx context.Context, word string, opts Options, allowSegments bool) WordResult {
	out := emptyWord(word)
	opts.PartOfSpeech = normalizePOSSelection(opts.PartOfSpeech)
	out.PartOfSpeech = opts.PartOfSpeech
	out.Tokens, out.Warnings = parseWord(word)
	labels := tokenLabels(out.Tokens)
	out.Transliteration = strings.Join(labels, "-")
	out.Diagram = buildDiagram(out.Tokens, opts.Experimental)
	if ctx.Err() != nil {
		out.Statistics.Status = "cancelled"
		out.Warnings = append(out.Warnings, "Analysis cancelled before the check was completed.")
		return out
	}
	if len(labels) == 0 {
		return out
	}
	if len(labels) > 24 {
		out.Statistics.Status = "blocked"
		out.Warnings = append(out.Warnings, "Limit of 24 signs per written word. The word is retained but not searched.")
		return out
	}
	blocked := false
	for _, s := range out.Tokens {
		if s.Category == "unknown" {
			if !opts.Experimental || !supportedHypothesis(s.ID) {
				blocked = true
				out.Warnings = append(out.Warnings, "Sign "+s.ID+" has no active, sufficiently established phonetic value. It remains untranscribed.")
			} else {
				out.Warnings = append(out.Warnings, "Experimental interpretation of "+s.ID+": the proposed values are not established readings.")
			}
		}
	}
	if blocked {
		out.Statistics.Status = "blocked"
		return out
	}
	out.Statistics.Status = "complete"
	keys, cut := queryKeys(labels)
	out.Statistics.SearchKeys = len(keys)
	if cut {
		out.Statistics.Status = "partial"
		out.Warnings = append(out.Warnings, "Alternative spellings exceed the search limit (4,096 keys). Results are partial.")
	}
	ids := make(map[uint32]bool)
	for _, key := range keys {
		for _, id := range e.index[key] {
			ids[id] = true
		}
	}
	matches := []Match{}
	orderedIDs := make([]int, 0, len(ids))
	for id := range ids {
		orderedIDs = append(orderedIDs, int(id))
	}
	sort.Ints(orderedIDs)
	computedForms := make(map[string]bool)
	checkedWords := make(map[string]bool)
	matchedForms := make(map[string]bool)
	matchedWords := make(map[string]bool)
	for _, id := range orderedIDs {
		if ctx.Err() != nil {
			out.Statistics.Status = "cancelled"
			out.Warnings = append(out.Warnings, "Analysis cancelled before all candidate forms were checked.")
			break
		}
		// These counts describe the candidates actually checked for this term.
		// They are independent of the display limit and of morphological duplicates.
		f := e.data.Forms[id]
		out.Statistics.CandidateEntries++
		kind := e.formPOS(id)
		if kind == 0 {
			out.Statistics.UnclassifiedEntries++
		}
		if !selectedPOS(kind, opts.PartOfSpeech) {
			out.Statistics.ExcludedEntries++
			continue
		}
		computedForms[e.phones[id]] = true
		checkedWords[f.Form] = true
		out.Statistics.CheckedEntries++
		trace, score, ok := matchTokens(e.phones[id], labels, opts.Experimental)
		if !ok {
			continue
		}
		m := e.makeMatch(f, e.phones[id])
		analysis, mKind := e.selectAnalysisPOS(f, opts.PartOfSpeech)
		m.Analysis = analysis
		m.PartsOfSpeech = posLabels(mKind)
		m.Rules = trace
		m.Score = score
		if strings.Contains(e.phones[id], "z") {
			m.Note = "The phonetic column of the revised table includes /z/. The other Greek equivalents κι/γι/χι/δι/πι/βι/φι are checked as single sequences."
		}
		accepted, doubtful, accept, doubt, reason, evidence := e.reviewMorpheus(f, analysis, mKind)
		if doubt {
			suspect := m
			suspect.Analysis = doubtful
			suspect.MorphologyReview = reason
			out.DoubtfulMatches = append(out.DoubtfulMatches, suspect)
		}
		if accept {
			m.Analysis = accepted
			m.MorphologyEvidence = evidence
			matchedForms[e.phones[id]] = true
			matchedWords[f.Form] = true
			matches = append(matches, m)
		}
	}
	if opts.PartOfSpeech != "all" && out.Statistics.UnclassifiedEntries > 0 {
		out.Warnings = append(out.Warnings, fmt.Sprintf("%d candidate lexical records without a documented part of speech were omitted. Select No filter to check them. They also remain available in the separate Dictionaries tab.", out.Statistics.UnclassifiedEntries))
	}
	out.DoubtfulMatches = mergeMatches(out.DoubtfulMatches)
	out.Statistics.DoubtfulEntries = len(out.DoubtfulMatches)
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
	out.MatchedPhonetics = matchedPhoneticIndex(matches)
	// This separate view covers every compatible form, independently of the
	// old row pagination. Etymology annotations never remove or rerank matches.
	out.LemmaGroups = e.groupLemmas(matches)
	out.TotalLemmas = len(out.LemmaGroups)
	out.TotalMatches = len(matches)
	out.Statistics.ComputedForms = len(computedForms)
	out.Statistics.CheckedWords = len(checkedWords)
	out.Statistics.MatchedForms = len(matchedForms)
	out.Statistics.MatchedWords = len(matchedWords)
	out.Statistics.MatchedEntries = len(matches)
	// Paginate after complete matching, deduplication and deterministic sorting.
	// Every compatible row remains reachable, including lower-ranked diphthong
	// readings such as a-ko-ro -> aiklon beyond the former first-50 display.
	start := opts.Offset
	if start < 0 {
		start = 0
	}
	if start > len(matches) {
		start = len(matches)
	}
	end := start + opts.Limit
	if end > len(matches) {
		end = len(matches)
	}
	out.MatchOffset = start
	out.NextOffset = end
	out.HasMore = end < len(matches)
	out.Truncated = start > 0 || out.HasMore
	matches = matches[start:end]
	out.Matches = matches
	out.Statistics.DisplayedEntries = len(matches)
	populateExactPhonetics(&out, opts.Experimental)
	if out.TotalMatches == 0 && out.Statistics.Status != "cancelled" {
		out.Warnings = append(out.Warnings, "No compatible form was found in the local data. This does not prove that the Mycenaean word did not exist. Revised spelling rules and Greek equivalents are applied without an additional etymological stage.")
	}
	for _, label := range labels {
		if strings.HasPrefix(label, "q") {
			out.Warnings = append(out.Warnings, "The q series retains atomic labiovelar values. Greek comparison uses the environments of the revised table, after auxiliary vowels and before j/w loss. The stem environment and Aeolic possibility remain interpretive hypotheses, without automatic etymology or dialect identification.")
			break
		}
	}
	if out.Transliteration == "pe-ma" {
		out.Warnings = append(out.Warnings, "The revised text questions /sperma/ and proposes /pemma/. Mechanically compatible readings are checked without semantic preference; the retained example does not confirm the disputed interpretation.")
	}

	if allowSegments && opts.Clitics && ctx.Err() == nil {
		out.Segments = e.segmentCliticsContext(ctx, labels, opts)
		if ctx.Err() != nil {
			out.Statistics.Status = "cancelled"
			out.Warnings = append(out.Warnings, "Analysis cancelled before separate clitic hypotheses were completed.")
		}
	}
	return out
}

func matchedPhoneticIndex(matches []Match) []MatchedPhonetic {
	result := []MatchedPhonetic{}
	positions := make(map[string]int)
	seenForms := make(map[string]map[string]bool)
	for offset, match := range matches {
		position, exists := positions[match.Phonetic]
		if !exists {
			position = len(result)
			positions[match.Phonetic] = position
			seenForms[match.Phonetic] = make(map[string]bool)
			result = append(result, MatchedPhonetic{Phonetic: match.Phonetic, GreekForms: []string{}, FirstMatchOffset: offset})
		}
		item := &result[position]
		item.MatchCount++
		if !seenForms[match.Phonetic][match.Form] {
			seenForms[match.Phonetic][match.Form] = true
			item.GreekForms = append(item.GreekForms, match.Form)
		}
	}
	return result
}

func (e *Engine) makeMatch(f FormRecord, phones string) Match {
	source := f.Source
	if source == "" {
		source = "Morpheus"
	}
	sources := []string{source}
	references := []EntryReference{}
	seen := map[string]bool{}
	for _, id := range f.EntryIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		if i, ok := e.entries[id]; ok {
			entry := e.data.Entries[i]
			sources = append(sources, entry.Source)
			references = append(references, EntryReference{ID: id, Source: entry.Source, Headword: entry.Headword, Reference: entry.Reference})
		}
	}
	lemma, lemmaKey := e.canonicalLemma(f)
	return Match{Form: f.Form, Lemma: lemma, LemmaKey: lemmaKey, Phonetic: displayPhonemes(phones), Source: source, Sources: uniqueStrings(sources), Analysis: f.Analysis, Gloss: f.Gloss, EntryIDs: f.EntryIDs, EntryReferences: references, Rules: []Rule{}, PartsOfSpeech: posLabels(e.classifyFormPOS(f))}
}

func mergeEntryReferences(first, second []EntryReference) []EntryReference {
	result := append([]EntryReference{}, first...)
	seen := map[string]bool{}
	for _, entry := range first {
		seen[entry.ID] = true
	}
	for _, entry := range second {
		if !seen[entry.ID] {
			result = append(result, entry)
			seen[entry.ID] = true
		}
	}
	return result
}

func mergeMatches(in []Match) []Match {
	out := []Match{}
	loc := map[string]int{}
	for _, m := range in {
		key := matchIdentity(m)
		if i, ok := loc[key]; ok {
			old := &out[i]
			old.Sources = uniqueStrings(append(old.Sources, m.Sources...))
			old.EntryIDs = uniqueStrings(append(old.EntryIDs, m.EntryIDs...))
			old.EntryReferences = mergeEntryReferences(old.EntryReferences, m.EntryReferences)
			old.PartsOfSpeech = uniqueStrings(append(old.PartsOfSpeech, m.PartsOfSpeech...))
			if len(m.RecoveryIDs) > 0 {
				old.RecoveryIDs = uniqueStrings(append(old.RecoveryIDs, m.RecoveryIDs...))
				old.RecoveryPaths = mergeRecoveryPaths(old.RecoveryPaths, m.RecoveryPaths)
			}
			old.Analysis = mergeAnalysisClauses(old.Analysis, m.Analysis)
			old.MorphologyReview = mergeAnalysisClauses(old.MorphologyReview, m.MorphologyReview)
			old.MorphologyEvidence = mergeAnalysisClauses(old.MorphologyEvidence, m.MorphologyEvidence)
			if old.Gloss == "" {
				old.Gloss = m.Gloss
			} else if m.Gloss != "" && old.Gloss != m.Gloss {
				old.Gloss = mergeAnalysisClauses(old.Gloss, m.Gloss)
			}
			if m.Score < old.Score {
				old.Score = m.Score
				old.Rules = m.Rules
			}
			continue
		}
		loc[key] = len(out)
		out = append(out, m)
	}
	return out
}
func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Search is a literal Greek dictionary lookup, independently of the Linear B matcher.
func (e *Engine) Search(query string, limit int) any {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	q := normalizeGreek(strings.TrimSpace(query))
	hesychiusQuery := normalizeHesychiusLookup(query)
	out := SearchResult{Results: []Match{}}
	if q == "" {
		return out
	}
	var exact, prefix []Match
	unique := map[string]bool{}
	for i, f := range e.data.Forms {
		key := e.searchKeys[i]
		matchQuery := q
		if f.Source == "Hesychius" {
			matchQuery = hesychiusQuery
		}
		if matchQuery == "" || !strings.HasPrefix(key, matchQuery) {
			continue
		}
		m := e.makeMatch(f, e.phones[i])
		_, doubtful, _, doubt, reason, evidence := e.reviewMorpheus(f, m.Analysis, e.formPOS(i))
		if doubt {
			m.MorphologyReview = reason + " Analyses requiring review: " + doubtful
		}
		m.MorphologyEvidence = evidence
		unique[matchIdentity(m)] = true
		if key == matchQuery {
			exact = append(exact, m)
			continue
		}
		if len(prefix) < limit*3 {
			prefix = append(prefix, m)
		}
	}
	all := mergeMatches(append(exact, prefix...))
	out.Total = len(unique)
	if len(all) > limit {
		all = all[:limit]
	}
	out.Truncated = out.Total > len(all)
	out.Results = all
	return out
}

func (e *Engine) segmentClitics(labels []string, opts Options) []WordResult {
	return e.segmentCliticsContext(context.Background(), labels, opts)
}

func (e *Engine) segmentCliticsContext(ctx context.Context, labels []string, opts Options) []WordResult {
	// A page offset for the full word does not skip the start of a different
	// hypothetical segment. Each segment has its own independent paging state.
	opts.Offset = 0
	if len(labels) < 2 {
		return nil
	}
	end := len(labels)
	parts := [][]string{}
	for end > 1 {
		last := labels[end-1]
		if last != "qe" && last != "de" && last != "mi" {
			break
		}
		parts = append([][]string{{last}}, parts...)
		end--
		if len(parts) >= 2 {
			break
		}
	}
	if len(parts) == 0 {
		return nil
	}
	base := e.analyzeExactWordContext(ctx, strings.Join(labels[:end], "-"), opts, false)
	_, documented := documentExamples[strings.Join(labels, "-")]
	if base.TotalMatches == 0 && len(base.DoubtfulMatches) == 0 && !documented {
		return nil
	}
	base.Label = "Possible base of the written group"
	base.Warnings = append(base.Warnings, "Segmentation is an alternative hypothesis under rule 9, not identification of a clitic from context.")
	out := []WordResult{base}
	for _, part := range parts {
		r := e.analyzeExactWordContext(ctx, strings.Join(part, "-"), opts, false)
		r.Label = "Possible clitic"
		if part[0] == "qe" {
			r.Phonetics = []Phonetic{{Phonetic: "kʷe", Greek: "τε", Rules: exampleRules([]string{"9", "3"}), Note: "Retained phonetic hypothesis /kʷe/. The revised table permits Greek τε/δε/θε and the Aeolic series πε/βε/φε without automatically identifying a clitic from context.", Kind: "documented"}}
		}
		out = append(out, r)
	}
	return out
}
