package engine

// This resolver supplies bibliography and etymology for an existing lemma. It
// does not change a Linear B match, reconstruct a form or rank its plausibility.
// Source transcription, reviewed summaries and reviewed lemma links are separate.

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const BeekesBibliography = "Beekes, Robert S. P. (2010), with the assistance of Lucien van Beek. Etymological Dictionary of Greek. 2 vols. Leiden Indo-European Etymological Dictionary Series 10/1–2. Leiden–Boston: Brill."

type LemmaEtymology struct {
	Provider    string            `json:"provider"`
	Status      string            `json:"status"`
	MatchMethod string            `json:"matchMethod"`
	Note        string            `json:"note"`
	Candidates  []BeekesCandidate `json:"candidates"`
}

type BeekesCitation struct {
	Bibliography string   `json:"bibliography"`
	Short        string   `json:"short"`
	Headword     string   `json:"headword"`
	Volume       int      `json:"volume"`
	PrintedPages []string `json:"printedPages"`
	PDFPages     []int    `json:"pdfPages"`
}

type BeekesCandidate struct {
	ID                string         `json:"id"`
	Headword          string         `json:"headword"`
	Summary           string         `json:"summary"`
	SummaryKind       string         `json:"summaryKind"`
	SummaryTruncated  bool           `json:"summaryTruncated"`
	Origin            string         `json:"origin"`
	RawOrigin         string         `json:"rawOrigin"`
	OriginReviewed    bool           `json:"originReviewed"`
	HeadwordReviewed  bool           `json:"headwordReviewed"`
	LinkReviewed      bool           `json:"linkReviewed"`
	ExtractionQuality string         `json:"extractionQuality"`
	Citation          BeekesCitation `json:"citation"`
	PDFURL            string         `json:"pdfUrl"`
	ArticleURL        string         `json:"articleUrl"`
}

type LemmaBeekesSourceRef struct {
	Volume      int       `json:"volume"`
	PrintedPage string    `json:"printedPage"`
	PDFPage     int       `json:"pdfPage"`
	Side        string    `json:"side,omitempty"`
	BBox        []float64 `json:"bbox,omitempty"`
}

type BeekesArticle struct {
	BeekesCandidate
	SourceEntryID      string                 `json:"sourceEntryId,omitempty"`
	Header             string                 `json:"header"`
	Text               string                 `json:"text"`
	Etymology          string                 `json:"etymology"`
	Sections           map[string]string      `json:"sections"`
	ReviewedSummary    string                 `json:"reviewedSummary"`
	SourceTextReviewed bool                   `json:"sourceTextReviewed"`
	SourceRefs         []LemmaBeekesSourceRef `json:"sourceRefs"`
	Notes              []string               `json:"notes"`
}

type LemmaBeekesMetadata struct {
	Available              bool     `json:"available"`
	Entries                int      `json:"entries"`
	IndexedEntries         int      `json:"indexedEntries"`
	ReviewedEntries        int      `json:"reviewedEntries"`
	PDFPages               int      `json:"pdfPages"`
	SourceSHA256           string   `json:"sourceSha256"`
	SourceCoverageComplete bool     `json:"sourceCoverageComplete"`
	TranscriptionReviewed  bool     `json:"transcriptionReviewed"`
	Bibliography           string   `json:"bibliography"`
	Notes                  []string `json:"notes"`
}

type lemmaBeekesLink struct {
	Lemma    string   `json:"lemma"`
	LemmaKey string   `json:"lemmaKey"`
	EntryIDs []string `json:"entryIds"`
}

type lemmaBeekesRecord struct {
	ID                string                 `json:"id"`
	SourceEntryID     string                 `json:"sourceEntryId"`
	Headword          string                 `json:"headword"`
	Header            string                 `json:"header"`
	Aliases           []string               `json:"aliases"`
	Origin            string                 `json:"origin"`
	RawOrigin         string                 `json:"rawOrigin"`
	ExtractionQuality string                 `json:"extractionQuality"`
	Volume            int                    `json:"volume"`
	PrintedPage       string                 `json:"printedPage"`
	PDFPage           int                    `json:"pdfPage"`
	Side              string                 `json:"side"`
	SourceRefs        []LemmaBeekesSourceRef `json:"sourceRefs"`
	Sections          map[string]string      `json:"sections"`
	Text              string                 `json:"text"`
	Notes             []string               `json:"notes"`
	LemmaLinks        []lemmaBeekesLink      `json:"lemmaLinks"`
	ReviewedSummary   string                 `json:"-"`
	Reviewed          bool                   `json:"-"`
}

type lemmaBeekesCorpus struct {
	SchemaVersion int `json:"schemaVersion"`
	Meta          struct {
		PDFPages               int    `json:"pdfPages"`
		SourceSHA256           string `json:"sourceSha256"`
		SourceCoverageComplete bool   `json:"sourceCoverageComplete"`
	} `json:"meta"`
	Entries []lemmaBeekesRecord `json:"entries"`
}

type lemmaBeekesReview struct {
	SchemaVersion int `json:"schemaVersion"`
	Review        struct {
		SourceSHA256 string `json:"sourceSHA256"`
	} `json:"review"`
	Entries []lemmaBeekesRecord `json:"entries"`
}

// LemmaBeekes is immutable after construction and may be shared by concurrent
// analyses. Public methods return copies of their mutable data.
type LemmaBeekes struct {
	records     []lemmaBeekesRecord
	byID        map[string]int
	exact       map[string][]int
	normalized  map[string][]int
	reviewedKey map[string][]int
	reviewedID  map[string][]int
	meta        LemmaBeekesMetadata
}

func decodeLemmaBeekes(raw []byte, compressed bool, into any) error {
	var reader io.Reader = bytes.NewReader(raw)
	if compressed {
		z, err := gzip.NewReader(reader)
		if err != nil {
			return err
		}
		defer z.Close()
		reader = z
	}
	d := json.NewDecoder(reader)
	if err := d.Decode(into); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("additional content after database")
		}
		return err
	}
	return nil
}

func NewLemmaBeekes(compressedJSON, reviewedJSON []byte) (*LemmaBeekes, error) {
	var corpus lemmaBeekesCorpus
	if err := decodeLemmaBeekes(compressedJSON, true, &corpus); err != nil {
		return nil, fmt.Errorf("Beekes: %w", err)
	}
	if corpus.SchemaVersion != 1 || len(corpus.Entries) == 0 || corpus.Meta.PDFPages < 1 {
		return nil, fmt.Errorf("Beekes: unsupported or empty database")
	}
	b := &LemmaBeekes{records: corpus.Entries, byID: map[string]int{}, exact: map[string][]int{}, normalized: map[string][]int{}, reviewedKey: map[string][]int{}, reviewedID: map[string][]int{}}
	for i := range b.records {
		r := &b.records[i]
		if r.ID == "" || r.Headword == "" || r.PDFPage < 1 || r.PDFPage > corpus.Meta.PDFPages || r.Volume < 1 || r.Volume > 2 || r.PrintedPage == "" {
			return nil, fmt.Errorf("Beekes: incomplete entry identity or reference %q", r.ID)
		}
		if _, ok := b.byID[r.ID]; ok {
			return nil, fmt.Errorf("Beekes: duplicate identity %q", r.ID)
		}
		b.byID[r.ID] = i
		// The automatically extracted corpus cannot grant itself review status.
		r.Reviewed = false
		r.LemmaLinks = nil
		if r.ExtractionQuality == "" || r.ExtractionQuality == "reviewed" {
			r.ExtractionQuality = "ocr_unreviewed"
		}
		if len(r.SourceRefs) == 0 {
			r.SourceRefs = []LemmaBeekesSourceRef{{Volume: r.Volume, PrintedPage: r.PrintedPage, PDFPage: r.PDFPage, Side: r.Side}}
		}
		for _, ref := range r.SourceRefs {
			if ref.PDFPage < 1 || ref.PDFPage > corpus.Meta.PDFPages || ref.Volume < 1 || ref.Volume > 2 || ref.PrintedPage == "" {
				return nil, fmt.Errorf("Beekes: invalid entry reference %q", r.ID)
			}
		}
	}
	if len(reviewedJSON) > 0 {
		var reviewed lemmaBeekesReview
		if err := decodeLemmaBeekes(reviewedJSON, false, &reviewed); err != nil {
			return nil, fmt.Errorf("Beekes review: %w", err)
		}
		if reviewed.SchemaVersion != 1 || reviewed.Review.SourceSHA256 == "" || reviewed.Review.SourceSHA256 != corpus.Meta.SourceSHA256 {
			return nil, fmt.Errorf("Beekes: review does not match the same source file")
		}
		seen := map[string]bool{}
		for _, review := range reviewed.Entries {
			i, found := b.byID[review.SourceEntryID]
			if !found || review.ID == "" || review.Headword == "" || seen[review.SourceEntryID] || seen[review.ID] {
				return nil, fmt.Errorf("Beekes: unknown or duplicate reviewed entry %q", review.ID)
			}
			if _, collision := b.byID[review.ID]; collision && review.ID != review.SourceEntryID {
				return nil, fmt.Errorf("Beekes: conflicting reviewed identity %q", review.ID)
			}
			r := &b.records[i]
			if review.Volume != r.Volume || !lemmaBeekesReviewPageMatches(review.PrintedPage, *r) || review.PDFPage != r.PDFPage {
				return nil, fmt.Errorf("Beekes: review changes the entry reference %q", review.ID)
			}
			for _, link := range review.LemmaLinks {
				if link.LemmaKey == "" || lemmaBeekesExactKey(link.Lemma) == "" || len(link.EntryIDs) == 0 {
					return nil, fmt.Errorf("Beekes: incomplete lemma link %q", review.ID)
				}
			}
			seen[review.SourceEntryID], seen[review.ID] = true, true
			r.SourceEntryID, r.ID = r.ID, review.ID
			r.Headword, r.Aliases = review.Headword, append([]string{}, review.Aliases...)
			r.Origin, r.RawOrigin = review.Origin, review.RawOrigin
			r.ReviewedSummary = review.Sections["ETYM"]
			r.LemmaLinks, r.Reviewed = review.LemmaLinks, true
			r.Notes = append(append([]string{}, r.Notes...), review.Notes...)
			b.byID[r.ID] = i
		}
	}
	indexed := 0
	for i, r := range b.records {
		forms := []string{r.Headword}
		// OCR aliases can include a grammatical label such as τοῦ. Only the
		// reviewed package may explicitly establish additional lemma spellings.
		if r.Reviewed {
			forms = append(forms, r.Aliases...)
		}
		seenExact, seenNormal := map[string]bool{}, map[string]bool{}
		for _, form := range forms {
			base := lemmaBeekesHeadwordBase(form)
			exact := lemmaBeekesExactKey(base)
			if exact == "" {
				continue
			}
			if !seenExact[exact] {
				b.exact[exact] = append(b.exact[exact], i)
				seenExact[exact] = true
			}
			normal := normalizeGreek(base)
			if !seenNormal[normal] {
				b.normalized[normal] = append(b.normalized[normal], i)
				seenNormal[normal] = true
			}
		}
		if len(seenExact) > 0 {
			indexed++
		}
		for _, link := range r.LemmaLinks {
			b.reviewedKey[link.LemmaKey] = appendUniqueLemmaIndex(b.reviewedKey[link.LemmaKey], i)
			for _, id := range link.EntryIDs {
				b.reviewedID[id] = appendUniqueLemmaIndex(b.reviewedID[id], i)
			}
		}
	}
	b.meta = LemmaBeekesMetadata{Available: true, Entries: len(b.records), IndexedEntries: indexed, PDFPages: corpus.Meta.PDFPages, SourceSHA256: corpus.Meta.SourceSHA256, SourceCoverageComplete: corpus.Meta.SourceCoverageComplete, Bibliography: BeekesBibliography, Notes: []string{
		"The user-supplied PDF and the previous index are included. PDF page numbers and printed pagination are distinguished.",
		"Reviewed Greek summaries and verified lemma links are recorded separately from the original uncorrected OCR.",
		"Search links lemmas to headwords; incidental mentions inside another entry do not establish its etymology for the mentioned lemma.",
		"Etymology provides bibliographic information. It does not change compatibility results or perform historical or morphological reconstruction.",
	}}
	for _, r := range b.records {
		if r.Reviewed {
			b.meta.ReviewedEntries++
		}
	}
	return b, nil
}

func appendUniqueLemmaIndex(indices []int, value int) []int {
	for _, old := range indices {
		if old == value {
			return indices
		}
	}
	return append(indices, value)
}

func lemmaBeekesReviewPageMatches(reviewPage string, r lemmaBeekesRecord) bool {
	if reviewPage == r.PrintedPage {
		return true
	}
	// A reviewed citation may state the complete range (e.g. λείπω 844–845),
	// while the extraction's printedPage stores only the entry's first page.
	// Accept that range only when every stated page is in the recorded source.
	pages := []int{}
	seen := map[int]bool{}
	for _, ref := range r.SourceRefs {
		n, err := strconv.Atoi(ref.PrintedPage)
		if err != nil || ref.Volume != r.Volume {
			return false
		}
		if !seen[n] {
			pages = append(pages, n)
			seen[n] = true
		}
	}
	if len(pages) < 2 {
		return false
	}
	for i := 1; i < len(pages); i++ {
		if pages[i] != pages[i-1]+1 {
			return false
		}
	}
	want := strconv.Itoa(pages[0]) + "-" + strconv.Itoa(pages[len(pages)-1])
	return strings.ReplaceAll(reviewPage, "–", "-") == want
}

func lemmaBeekesHeadwordBase(headword string) string {
	return strings.TrimSpace(strings.TrimRightFunc(strings.TrimSpace(headword), func(r rune) bool {
		return unicode.IsDigit(r) || strings.ContainsRune("⁰¹²³⁴⁵⁶⁷⁸⁹", r)
	}))
}

// Preserve accents, breathings and iota subscript for exact identity. Sorting
// the marks of each Greek letter makes NFC and equivalent decomposed input
// comparable without adding an external Unicode-normalization dependency.
func lemmaBeekesExactKey(value string) string {
	value = strings.TrimSpace(value)
	if _, ok := greekPhonemes(value); !ok {
		return ""
	}
	var out strings.Builder
	marks := []rune{}
	flush := func() {
		sort.Slice(marks, func(i, j int) bool { return marks[i] < marks[j] })
		for _, mark := range marks {
			out.WriteRune(mark)
		}
		marks = marks[:0]
	}
	for _, r := range decomposeGreek(value) {
		if unicode.Is(unicode.Mn, r) {
			marks = append(marks, r)
			continue
		}
		flush()
		r = unicode.ToLower(r)
		if r == 'ς' {
			r = 'σ'
		}
		out.WriteRune(r)
	}
	flush()
	return out.String()
}

func (b *LemmaBeekes) Metadata() LemmaBeekesMetadata {
	if b == nil {
		return LemmaBeekesMetadata{Bibliography: BeekesBibliography, Notes: []string{}}
	}
	m := b.meta
	m.Notes = append([]string{}, m.Notes...)
	return m
}

func (b *LemmaBeekes) Resolve(lemma, lemmaKey string, entryIDs []string) LemmaEtymology {
	out := LemmaEtymology{Provider: "Beekes", Status: "unavailable", MatchMethod: "none", Note: "Beekes database unavailable.", Candidates: []BeekesCandidate{}}
	if b == nil {
		return out
	}
	out.Status = "not_found"
	out.Note = "No reliable headword match was found in the Beekes index. This does not mean the lemma is absent from the PDF; OCR recognition and segmentation have not been comprehensively reviewed."
	exact := lemmaBeekesExactKey(lemma)
	if exact == "" {
		return out
	}
	ids := map[string]bool{}
	for _, id := range entryIDs {
		ids[id] = true
	}
	trusted := []int{}
	for _, i := range b.reviewedKey[lemmaKey] {
		for _, link := range b.records[i].LemmaLinks {
			if link.LemmaKey != lemmaKey || lemmaBeekesExactKey(link.Lemma) != exact {
				continue
			}
			for _, id := range link.EntryIDs {
				if ids[id] {
					trusted = appendUniqueLemmaIndex(trusted, i)
					break
				}
			}
		}
	}
	conflict := false
	if len(trusted) > 0 {
		for id := range ids {
			for _, mapped := range b.reviewedID[id] {
				present := false
				for _, i := range trusted {
					present = present || mapped == i
				}
				conflict = conflict || !present
			}
		}
	}
	indices := trusted
	linkReviewed := len(trusted) == 1 && !conflict
	if len(indices) > 0 {
		out.MatchMethod = "reviewed_lemma_identity"
		out.Note = "Reviewed link of this specific lemma identity to Beekes, based on the lemma, lemma key and recorded dictionary entry. Review concerns this link and the Greek summary; full OCR remains uncorrected."
	} else {
		indices = b.exact[exact]
		out.MatchMethod = "headword_exact"
		if len(indices) == 0 {
			indices = b.normalized[normalizeGreek(lemma)]
			out.MatchMethod = "headword_normalized"
		}
		out.Note = "Candidate match to a Beekes headword. The identity of this lemma and source recognition require review; homographs or different lemma keys are not automatically equated."
	}
	if len(indices) == 0 {
		out.MatchMethod = "none"
		out.Note = "No reliable headword match was found in the Beekes index. This does not mean the lemma is absent from the PDF; OCR recognition and segmentation have not been comprehensively reviewed."
		return out
	}
	out.Status = "candidate"
	if linkReviewed {
		out.Status = "reviewed"
	} else if len(indices) > 1 || conflict {
		out.Status = "ambiguous"
		out.Note = "Lemma link is ambiguous: multiple headwords or conflicting recorded lexical identities exist. Candidates are listed separately without selecting one as certain."
		if conflict {
			out.MatchMethod = "conflicting_source_identity"
		}
	}
	for _, i := range indices {
		out.Candidates = append(out.Candidates, b.candidate(i, linkReviewed))
	}
	return out
}

func (b *LemmaBeekes) candidate(index int, linkReviewed bool) BeekesCandidate {
	r := b.records[index]
	summary, kind := r.Sections["ETYM"], "ocr_excerpt"
	if r.ReviewedSummary != "" {
		summary, kind = r.ReviewedSummary, "reviewed_summary"
	}
	summary = strings.Join(strings.Fields(summary), " ")
	truncated := false
	if summary == "" {
		summary, kind = "No ETYM section was isolated in automatic transcription. Open the full entry or PDF page; absence of a section does not imply absence of etymology.", "no_etymology_text"
	} else if runes := []rune(summary); len(runes) > 800 {
		summary, truncated = string(runes[:800])+"…", true
	}
	return BeekesCandidate{ID: r.ID, Headword: r.Headword, Summary: summary, SummaryKind: kind, SummaryTruncated: truncated, Origin: r.Origin, RawOrigin: r.RawOrigin, OriginReviewed: r.Reviewed, HeadwordReviewed: r.Reviewed, LinkReviewed: linkReviewed, ExtractionQuality: r.ExtractionQuality, Citation: lemmaBeekesCitation(r), PDFURL: "/api/beekes/pdf#page=" + strconv.Itoa(r.PDFPage), ArticleURL: "/api/beekes/entry?id=" + url.QueryEscape(r.ID)}
}

func lemmaBeekesCitation(r lemmaBeekesRecord) BeekesCitation {
	c := BeekesCitation{Bibliography: BeekesBibliography, Headword: r.Headword, Volume: r.Volume, PrintedPages: []string{}, PDFPages: []int{}}
	printed, pdf := map[string]bool{}, map[int]bool{}
	for _, ref := range r.SourceRefs {
		if ref.PrintedPage != "" && !printed[ref.PrintedPage] {
			printed[ref.PrintedPage] = true
			c.PrintedPages = append(c.PrintedPages, ref.PrintedPage)
		}
		if ref.PDFPage > 0 && !pdf[ref.PDFPage] {
			pdf[ref.PDFPage] = true
			c.PDFPages = append(c.PDFPages, ref.PDFPage)
		}
	}
	volume := "I"
	if r.Volume == 2 {
		volume = "II"
	}
	c.Short = "Beekes 2010, vol. " + volume + ", p. " + strings.Join(c.PrintedPages, ", ") + ", s.v. “" + r.Headword + "”."
	return c
}

func (b *LemmaBeekes) Entry(id string) (BeekesArticle, bool) {
	if b == nil {
		return BeekesArticle{}, false
	}
	i, ok := b.byID[id]
	if !ok {
		return BeekesArticle{}, false
	}
	r := b.records[i]
	sections := map[string]string{}
	for name, text := range r.Sections {
		sections[name] = text
	}
	refs := make([]LemmaBeekesSourceRef, len(r.SourceRefs))
	for j, ref := range r.SourceRefs {
		refs[j] = ref
		refs[j].BBox = append([]float64{}, ref.BBox...)
	}
	return BeekesArticle{BeekesCandidate: b.candidate(i, false), SourceEntryID: r.SourceEntryID, Header: r.Header, Text: r.Text, Etymology: r.Sections["ETYM"], Sections: sections, ReviewedSummary: r.ReviewedSummary, SourceTextReviewed: false, SourceRefs: refs, Notes: append([]string{}, r.Notes...)}, true
}
