package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func lemmaBeekesFixture(t *testing.T, entries []map[string]any, reviewed []map[string]any) (*LemmaBeekes, error) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"schemaVersion": 1, "meta": map[string]any{"pdfPages": 930, "sourceSha256": "fixture-source", "sourceCoverageComplete": true}, "entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	var zipped bytes.Buffer
	z := gzip.NewWriter(&zipped)
	if _, err := z.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	reviewJSON, err := json.Marshal(map[string]any{"schemaVersion": 1, "review": map[string]any{"sourceSHA256": "fixture-source"}, "entries": reviewed})
	if err != nil {
		t.Fatal(err)
	}
	return NewLemmaBeekes(zipped.Bytes(), reviewJSON)
}

func lemmaBeekesFixtureEntry(id, headword string) map[string]any {
	return map[string]any{"id": id, "headword": headword, "pdfPage": 32, "volume": 1, "printedPage": "16", "sections": map[string]string{"ETYM": "Original OCR etymology; a rejected *root is not an accepted reconstruction."}, "text": "The complete original article.", "origin": "IE", "rawOrigin": "IE?", "extractionQuality": "ocr_unreviewed"}
}

func TestLemmaBeekesReviewedCorpus(t *testing.T) {
	gzipJSON, err := os.ReadFile("../data/beekes.json.gz")
	if os.IsNotExist(err) {
		t.Skip("Optional private Beekes corpus not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	reviewJSON, err := os.ReadFile("../data/beekes-reviewed.json")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewLemmaBeekes(gzipJSON, reviewJSON)
	if err != nil {
		t.Fatal(err)
	}
	meta := b.Metadata()
	if !meta.Available || meta.Entries != 7314 || meta.ReviewedEntries != 13 || meta.PDFPages != 930 || meta.TranscriptionReviewed || meta.SourceSHA256 != "bb4e0bafc794083c6ae1c6de1add06d1297c1a2093e3ff519f7105534b26276a" {
		t.Fatalf("Unexpected source coverage/review metadata: %+v", meta)
	}
	var reviewed lemmaBeekesReview
	if err := json.Unmarshal(reviewJSON, &reviewed); err != nil {
		t.Fatal(err)
	}
	for _, entry := range reviewed.Entries {
		for _, link := range entry.LemmaLinks {
			t.Run(entry.ID+"/"+link.LemmaKey, func(t *testing.T) {
				r := b.Resolve(link.Lemma, link.LemmaKey, link.EntryIDs)
				if r.Status != "reviewed" || len(r.Candidates) != 1 || r.Candidates[0].ID != entry.ID || !r.Candidates[0].LinkReviewed {
					t.Fatalf("Reviewed link not retained: %+v", r)
				}
				c := r.Candidates[0]
				if c.SummaryKind != "reviewed_summary" || c.Summary != entry.Sections["ETYM"] || !c.OriginReviewed || !c.HeadwordReviewed || c.Citation.Volume != entry.Volume || c.Citation.PrintedPages[0] != entry.SourceRefs[0].PrintedPage || c.Citation.PDFPages[0] != entry.PDFPage {
					t.Fatalf("Reviewed summary/source reference changed: %+v", c)
				}
				article, found := b.Entry(entry.SourceEntryID)
				if !found || article.ID != entry.ID || article.SourceTextReviewed || article.ReviewedSummary != c.Summary || article.Etymology == c.Summary || article.Text == "" {
					t.Fatal("Original OCR and reviewed summary must be separate, with original ID retained")
				}
			})
		}
	}
	for _, test := range []struct{ lemma, id, printed, pdf string }{{"κακός", "beekes-p0333-r-e05", "619", "/api/beekes/pdf#page=333"}, {"ποιμήν", "beekes-p0634-r-e01", "1217", "/api/beekes/pdf#page=634"}} {
		t.Run(test.lemma, func(t *testing.T) {
			r := b.Resolve(test.lemma, "unreviewed-key", nil)
			if r.Status != "candidate" || len(r.Candidates) != 1 || r.Candidates[0].ID != test.id || r.Candidates[0].LinkReviewed || r.Candidates[0].OriginReviewed || r.Candidates[0].SummaryKind != "ocr_excerpt" || r.Candidates[0].Citation.PrintedPages[0] != test.printed || r.Candidates[0].PDFURL != test.pdf {
				t.Fatalf("Unreviewed source must remain a candidate: %+v", r)
			}
		})
	}
	if r := b.Resolve("φλύω", "flu/w", nil); r.Status != "ambiguous" || len(r.Candidates) != 2 || r.Candidates[0].ID == r.Candidates[1].ID {
		t.Fatalf("Numbered homonyms were merged: %+v", r)
	}
	if r := b.Resolve("ἀγρός", "a)gro/s", []string{"n941", "n941", "additional-source"}); r.Status != "reviewed" {
		t.Fatalf("A duplicate or supplemental source must not erase the recorded identity: %+v", r)
	}
	if r := b.Resolve("ἀγρός", "a)gro/s", []string{"n941", "n2379"}); r.Status != "ambiguous" || r.MatchMethod != "conflicting_source_identity" || r.Candidates[0].LinkReviewed {
		t.Fatalf("Conflicting known identities must not receive reviewed linkage: %+v", r)
	}
	if r := b.Resolve("ἀγρός", "a)gro/s2", []string{"n941"}); r.Status != "candidate" || r.Candidates[0].LinkReviewed {
		t.Fatalf("A different numbered lemma key was promoted to reviewed: %+v", r)
	}
	if r := b.Resolve("ἀγρός", "a)gro/s", []string{"n941"}); r.Status != "reviewed" {
		t.Fatalf("NFD input lost exact reviewed identity: %+v", r)
	}
}

func TestLemmaBeekesExactAndUncertainIdentity(t *testing.T) {
	light := lemmaBeekesFixtureEntry("light", "φῶς")
	person := lemmaBeekesFixtureEntry("person", "φώς")
	light["indexTerms"], light["aliases"] = []string{"ἀγρός"}, []string{"τοῦ"}
	light["text"] = "Mentioned cognate ἀγρός and grammatical label τοῦ are not this entry's headword."
	b, err := lemmaBeekesFixture(t, []map[string]any{light, person}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"φῶς", "φῶς", "ΦΩ͂Σ"} {
		r := b.Resolve(value, "", nil)
		if r.Status != "candidate" || len(r.Candidates) != 1 || r.Candidates[0].ID != "light" || r.MatchMethod != "headword_exact" {
			t.Fatalf("Accent/NFD distinction lost for %q: %+v", value, r)
		}
	}
	if r := b.Resolve("φώς", "", nil); len(r.Candidates) != 1 || r.Candidates[0].ID != "person" {
		t.Fatalf("Different accent was merged with φῶς: %+v", r)
	}
	if r := b.Resolve("φως", "", nil); r.Status != "ambiguous" || len(r.Candidates) != 2 || r.MatchMethod != "headword_normalized" {
		t.Fatalf("Unaccented query must retain competing identities: %+v", r)
	}
	for _, query := range []string{"ἀγρός", "τοῦ", "ἀνυπαρκτολήμμα", ""} {
		if r := b.Resolve(query, "", nil); r.Status != "not_found" || len(r.Candidates) != 0 {
			t.Fatalf("Body mention, noisy alias or absent lemma was attached: %q %+v", query, r)
		}
	}
	var missing *LemmaBeekes
	if r := missing.Resolve("φῶς", "", nil); r.Status != "unavailable" || r.Candidates == nil || missing.Metadata().Available {
		t.Fatalf("Nil resolver did not return a structured unavailable result: %+v", r)
	}
}

func TestLemmaBeekesSourceCitationAndArticle(t *testing.T) {
	entry := lemmaBeekesFixtureEntry("source", "ἀγρός")
	entry["sourceRefs"] = []map[string]any{{"volume": 1, "printedPage": "16", "pdfPage": 32, "side": "left", "bbox": []int{1, 2, 3, 4}}, {"volume": 1, "printedPage": "17", "pdfPage": 32, "side": "right"}}
	entry["sections"] = map[string]string{"ETYM": strings.Repeat("α", 901)}
	review := map[string]any{"id": "reviewed", "sourceEntryId": "source", "headword": "ἀγρός", "volume": 1, "printedPage": "16", "pdfPage": 32, "origin": "IE", "rawOrigin": "IE", "sections": map[string]string{"ETYM": "Επιμελημένη περίληψη, όχι αυτούσιο κείμενο."}, "lemmaLinks": []map[string]any{{"lemma": "ἀγρός", "lemmaKey": "a)gro/s", "entryIds": []string{"n941"}}}}
	b, err := lemmaBeekesFixture(t, []map[string]any{entry}, []map[string]any{review})
	if err != nil {
		t.Fatal(err)
	}
	article, found := b.Entry("reviewed")
	if !found || article.Etymology != strings.Repeat("α", 901) || article.Sections["ETYM"] != article.Etymology || article.SourceTextReviewed || article.ReviewedSummary == article.Etymology {
		t.Fatalf("Original full ETYM was replaced by the summary: %+v", article)
	}
	if strings.Join(article.Citation.PrintedPages, ",") != "16,17" || len(article.Citation.PDFPages) != 1 || article.Citation.PDFPages[0] != 32 || !strings.Contains(article.Citation.Short, "p. 16, 17") || strings.Contains(article.Citation.Short, "p. 32") || article.PDFURL != "/api/beekes/pdf#page=32" {
		t.Fatalf("Printed/PDF citations conflated or incomplete: %+v", article.Citation)
	}
	article.Sections["ETYM"] = "mutated"
	article.SourceRefs[0].BBox[0] = 999
	again, _ := b.Entry("source")
	if again.Etymology != strings.Repeat("α", 901) || again.Sections["ETYM"] == "mutated" || again.SourceRefs[0].BBox[0] == 999 {
		t.Fatal("Returning an article exposed mutable resolver state")
	}
	if _, found := b.Entry("missing"); found {
		t.Fatal("Missing article should not be fabricated")
	}
	plain, err := lemmaBeekesFixture(t, []map[string]any{entry}, nil)
	if err != nil {
		t.Fatal(err)
	}
	candidate := plain.Resolve("ἀγρός", "", nil).Candidates[0]
	if !candidate.SummaryTruncated || len([]rune(candidate.Summary)) != 801 || candidate.SummaryKind != "ocr_excerpt" || candidate.OriginReviewed {
		t.Fatalf("Long OCR preview must be bounded and marked: %+v", candidate)
	}
	entry["sections"] = map[string]string{}
	empty, err := lemmaBeekesFixture(t, []map[string]any{entry}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c := empty.Resolve("ἀγρός", "", nil).Candidates[0]; c.SummaryKind != "no_etymology_text" || c.Summary == "" {
		t.Fatalf("Missing ETYM must be explicitly distinguished: %+v", c)
	}
}

func TestLemmaBeekesRejectsBrokenReview(t *testing.T) {
	entry := lemmaBeekesFixtureEntry("source", "ἀγρός")
	for _, review := range []map[string]any{
		{"id": "reviewed", "sourceEntryId": "unknown", "headword": "ἀγρός", "pdfPage": 32, "volume": 1, "printedPage": "16"},
		{"id": "reviewed", "sourceEntryId": "source", "headword": "ἀγρός", "pdfPage": 33, "volume": 1, "printedPage": "16"},
		{"id": "reviewed", "sourceEntryId": "source", "headword": "ἀγρός", "pdfPage": 32, "volume": 1, "printedPage": "99"},
	} {
		if b, err := lemmaBeekesFixture(t, []map[string]any{entry}, []map[string]any{review}); err == nil || b != nil {
			t.Fatal("A broken source/page crosswalk must not publish a resolver")
		}
	}
	if b, err := lemmaBeekesFixture(t, []map[string]any{entry, entry}, nil); err == nil || b != nil {
		t.Fatal("Duplicate original entry IDs must be rejected")
	}
}
