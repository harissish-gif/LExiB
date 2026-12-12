package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// These deliberately small synthetic forms isolate written-sign restoration;
// they are not additions to or claims about the bundled historical lexicons.
func recoveryFixture(t *testing.T) *Engine {
	t.Helper()
	data := dataFile{Meta: map[string]any{}, Entries: []EntryRecord{
		{ID: "fixture-harmotos", Headword: "ἁρμοτός", Key: "fixture-harmotos", Text: "Synthetic nominal fixture", Source: "LSJ"},
		{ID: "fixture-phuta", Headword: "φύτα", Key: "fixture-phuta", Text: "Synthetic nominal fixture", Source: "LSJ"},
	}, Forms: []FormRecord{
		{Form: "ἁρμότα", Lemma: "ἁρμοτός", Key: "fixture-harmotos", Analysis: "neut nom/acc pl", Source: "Morpheus", EntryIDs: []string{"fixture-harmotos"}},
		{Form: "φύτα", Lemma: "φύτα", Key: "fixture-phuta", Analysis: "neut nom/acc pl", Source: "Morpheus", EntryIDs: []string{"fixture-phuta"}},
		{Form: "φυτά", Lemma: "φύτα", Key: "fixture-phuta", Analysis: "neut nom/acc pl", Source: "Morpheus", EntryIDs: []string{"fixture-phuta"}},
		{Form: "φύτα", Lemma: "φυτάω", Key: "fixture-verb", Analysis: "pres ind act 3rd sg", Source: "Morpheus"},
		{Form: "πάτα", Lemma: "πάτα", Key: "fixture-pata", Analysis: "adverb", Source: "Morpheus"},
		{Form: "αἶκλον", Lemma: "αἶκλον", Key: "fixture-aiklon", Source: "Morpheus"},
	}}
	pos := map[string]any{"lemmas": map[string][]string{
		"fixture-harmotos": {"nominal"}, "fixture-phuta": {"nominal"}, "fixture-verb": {"verb"},
	}}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, pos))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func recoveryCompletionFor(t *testing.T, word WordResult, spelling string) RecoveryCompletion {
	t.Helper()
	if word.Recovery == nil {
		t.Fatal("missing recovery summary")
	}
	for _, completion := range word.Recovery.Completions {
		if completion.Transliteration == spelling {
			return completion
		}
	}
	t.Fatalf("completion %q missing", spelling)
	return RecoveryCompletion{}
}

func TestKnownMissingSignRecoversExactMatches(t *testing.T) {
	e := recoveryFixture(t)
	exact := e.analyzeWord("a-mo-ta", Options{Limit: 500, PartOfSpeech: "nominal"}, false)
	if exact.TotalMatches == 0 {
		t.Fatal("fixture did not exercise a-mo-ta")
	}
	recovered := e.Analyze(AnalyzeRequest{Input: "a-?-ta", Options: Options{Limit: 500, PartOfSpeech: "nominal"}}).(AnalyzeResult).Words[0]
	completion := recoveryCompletionFor(t, recovered, "a-mo-ta")
	if completion.InsertedSign.ID != "*15" || !reflect.DeepEqual(completion.InsertionPositions, []int{2}) || completion.TotalMatches != exact.TotalMatches || completion.TotalLemmas != exact.TotalLemmas {
		t.Fatalf("missing mo lost its exact spelling or counts: %+v", completion)
	}
	if !reflect.DeepEqual(completion.Tokens, exact.Tokens) || !reflect.DeepEqual(completion.Diagram, exact.Diagram) || completion.Statistics != exact.Statistics {
		t.Fatal("completed spelling did not use the original exact analysis")
	}
	for _, want := range exact.Matches {
		found := false
		for _, got := range recovered.Matches {
			if got.Form != want.Form || got.LemmaKey != want.LemmaKey {
				continue
			}
			for _, path := range got.RecoveryPaths {
				if path.RecoveryID == completion.ID {
					found = true
					if !reflect.DeepEqual(path.Rules, want.Rules) || path.Score != want.Score || !reflect.DeepEqual(got.EntryReferences, want.EntryReferences) {
						t.Fatal("exact lexical attribution/rule trace was changed by restoration")
					}
				}
			}
		}
		if !found {
			t.Fatalf("compatible a-mo-ta form %q lost", want.Form)
		}
	}
}

func TestKnownMissingSignPositionsAndCanonicalIdentity(t *testing.T) {
	e := recoveryFixture(t)
	for _, test := range []struct {
		input    string
		sign     string
		position int
	}{
		{"?-mo-ta", "*08", 1}, {"a-?-ta", "*15", 2}, {"a-mo-?", "*59", 3}, {"*08-?-𐀲", "*15", 2},
	} {
		word := e.Analyze(AnalyzeRequest{Input: test.input, Options: Options{MissingSignMode: "known", Limit: 500}}).(AnalyzeResult).Words[0]
		completion := recoveryCompletionFor(t, word, "a-mo-ta")
		if completion.InsertedSign.ID != test.sign || !reflect.DeepEqual(completion.InsertionPositions, []int{test.position}) {
			t.Fatalf("wrong known slot for %q: %+v", test.input, completion)
		}
		seen := map[string]bool{}
		for _, c := range word.Recovery.Completions {
			if seen[c.InsertedSign.ID] || !reflect.DeepEqual(c.InsertionPositions, []int{test.position}) || len(c.Tokens) != 3 || len(c.Diagram.Slots) == 0 {
				t.Fatal("aliases duplicated a sign, an unmarked slot changed, or a diagram was omitted")
			}
			seen[c.InsertedSign.ID] = true
			for i, token := range c.Tokens {
				if i != test.position-1 && token.ID != completion.Tokens[i].ID {
					t.Fatal("restoration changed an existing written sign")
				}
			}
		}
		if len(seen) != 73 || word.Recovery.Statistics.RawInsertionRoutes != 73 || word.Recovery.Statistics.UniqueCompletions != 73 || word.Recovery.Statistics.CompletedCompletions != 73 {
			t.Fatalf("search did not check exactly the 73 standard canonical signs: %+v", word.Recovery.Statistics)
		}
	}
}

func TestMissingSignRejectsInvalidAndUnknownPosition(t *testing.T) {
	e := recoveryFixture(t)
	for _, test := range []struct{ input, mode string }{
		{"a-?-?", "none"}, {"a--?-ta", "known"}, {"a-foo-?", "known"}, {"a-*47-?", "known"},
		{"a-??-?", "known"}, {"a-ta", "known"}, {"a-ta", "unknown"}, {"a-?-ta", "unknown"},
		{"a-?-ta", "invalid"}, {strings.Repeat("a-", 24) + "?", "known"},
	} {
		t.Run(test.mode+":"+test.input, func(t *testing.T) {
			word := e.Analyze(AnalyzeRequest{Input: test.input, Options: Options{MissingSignMode: test.mode, Experimental: true}}).(AnalyzeResult).Words[0]
			if word.Recovery == nil || word.Recovery.Status != "blocked" || word.Statistics.Status != "blocked" || len(word.Recovery.Completions) != 0 || word.Recovery.Statistics.ProcessedCompletions != 0 || word.TotalMatches != 0 || word.Statistics.CheckedEntries != 0 || len(word.Warnings) == 0 {
				t.Fatal("invalid or unknown-position request launched recovery or lacked a reason")
			}
		})
	}
}

func TestMissingSignExperimentalCoverage(t *testing.T) {
	e := recoveryFixture(t)
	for _, experimental := range []bool{false, true} {
		word := e.Analyze(AnalyzeRequest{Input: "a-?-ta", Options: Options{Experimental: experimental}}).(AnalyzeResult).Words[0]
		coverage := word.Recovery.Coverage
		want := 73
		if experimental {
			want = 84
		}
		if coverage.ActiveSignCount != want || len(word.Recovery.Completions) != want || coverage.StandardSignCount != 73 || coverage.ExperimentalSignCount != want-73 || coverage.Experimental != experimental {
			t.Fatalf("wrong active registry coverage: %+v", coverage)
		}
		active := map[string]bool{}
		for _, completion := range word.Recovery.Completions {
			active[completion.InsertedSign.ID] = true
			if completion.InsertedSign.Category == "unknown" && (!experimental || !supportedHypothesis(completion.InsertedSign.ID)) {
				t.Fatal("unsupported or disabled hypothesis entered the search")
			}
		}
		for _, omission := range coverage.OmittedSigns {
			if active[omission.Sign.ID] || omission.Reason == "" {
				t.Fatal("omission coverage is ambiguous or unexplained")
			}
		}
		for _, id := range []string{"*19", "*34", "*47", "*49", "*89"} {
			if active[id] {
				t.Fatalf("unsupported sign %s was invented", id)
			}
		}
		if active["*18"] != experimental || active["*92"] != experimental || len(coverage.OmittedSigns)+len(active) != len(Signs()) {
			t.Fatal("experimental gating or explicit omissions lost registry signs")
		}
	}
	blocked := e.Analyze(AnalyzeRequest{Input: "*18-?"}).(AnalyzeResult).Words[0]
	if blocked.Recovery.Status != "blocked" || len(blocked.Recovery.Completions) != 0 {
		t.Fatal("disabled preserved sign launched repeated blocked searches")
	}
}

func TestMissingSignUnionProvenanceAndPagination(t *testing.T) {
	e := recoveryFixture(t)
	request := AnalyzeRequest{Input: "?-ta", Options: Options{Limit: 500, PartOfSpeech: "nominal"}}
	all := e.Analyze(request).(AnalyzeResult).Words[0]
	if all.TotalMatches < 2 || all.TotalLemmas != 1 {
		t.Fatalf("fixture did not exercise union and complete lemma grouping: %d / %d", all.TotalMatches, all.TotalLemmas)
	}
	hasMultiplePaths := false
	pathCount := 0
	for _, match := range all.Matches {
		if match.LemmaKey != "fixture-phuta" || !reflect.DeepEqual(match.PartsOfSpeech, []string{"nominal"}) {
			t.Fatal("POS filtering changed when completions were united")
		}
		pathCount += len(match.RecoveryPaths)
		seen := map[string]bool{}
		for _, path := range match.RecoveryPaths {
			if seen[path.RecoveryID] {
				t.Fatal("one completed spelling was duplicated in a lexical row")
			}
			seen[path.RecoveryID] = true
			exact := e.analyzeWord(path.Transliteration, Options{Limit: 500, PartOfSpeech: "nominal"}, false)
			found := false
			for _, candidate := range exact.Matches {
				if candidate.Form == match.Form && candidate.LemmaKey == match.LemmaKey {
					found = true
					if candidate.Score != path.Score || !reflect.DeepEqual(candidate.Rules, path.Rules) {
						t.Fatal("path used another spelling's rule trace or score")
					}
				}
			}
			if !found {
				t.Fatal("union contains a form absent from its claimed completion")
			}
		}
		if len(seen) > 1 {
			hasMultiplePaths = true
		}
	}
	if !hasMultiplePaths || all.Recovery.Statistics.MatchPaths != pathCount || all.Recovery.Statistics.DeduplicatedMatches != all.TotalMatches || all.Recovery.Statistics.Work.MatchedEntries <= all.TotalMatches {
		t.Fatal("different completion paths or work-versus-union counts were lost")
	}
	for _, form := range all.LemmaGroups[0].Forms {
		match := all.Matches[form.FirstMatchOffset]
		if !reflect.DeepEqual(form.RecoveryPaths, match.RecoveryPaths) || !reflect.DeepEqual(form.RecoveryIDs, match.RecoveryIDs) {
			t.Fatal("complete lemma view lost form-specific recovery provenance")
		}
	}
	var pages []Match
	for offset := 0; offset < all.TotalMatches; offset++ {
		request.Options.Limit = 1
		request.Options.Offset = offset
		page := e.Analyze(request).(AnalyzeResult).Words[0]
		pages = append(pages, page.Matches...)
		if !reflect.DeepEqual(page.LemmaGroups, all.LemmaGroups) || !reflect.DeepEqual(page.Recovery, all.Recovery) || page.TotalMatches != all.TotalMatches {
			t.Fatal("pagination changed a completion or discarded later lemma forms")
		}
	}
	if !reflect.DeepEqual(pages, all.Matches) {
		t.Fatal("union was paginated before all completions were merged")
	}
}

func TestMissingSignCliticsPreserved(t *testing.T) {
	e := statisticsFixture(t)
	word := e.Analyze(AnalyzeRequest{Input: "e-?-qe", Options: Options{Clitics: true, Limit: 1, Offset: 100}}).(AnalyzeResult).Words[0]
	completion := recoveryCompletionFor(t, word, "e-ke-qe")
	exact := e.analyzeWord("e-ke-qe", Options{Clitics: true, Limit: 500}, true)
	if len(completion.Segments) != len(exact.Segments) || len(completion.Segments) != 2 || word.Recovery.Statistics.SegmentWork.CheckedEntries == 0 {
		t.Fatal("enabled clitic analyses were silently discarded")
	}
	for i, segment := range completion.Segments {
		if segment.TotalMatches != exact.Segments[i].TotalMatches || segment.MatchOffset != 0 || len(segment.Matches) != segment.TotalMatches {
			t.Fatal("parent recovery page truncated an independent segment")
		}
		for _, match := range segment.Matches {
			if !reflect.DeepEqual(match.RecoveryIDs, []string{completion.ID}) || len(match.RecoveryPaths) != 1 || match.RecoveryPaths[0].Transliteration != "e-ke-qe" {
				t.Fatal("clitic result lost its completed full-word context")
			}
		}
	}
	without := e.Analyze(AnalyzeRequest{Input: "e-?-qe"}).(AnalyzeResult).Words[0]
	if len(recoveryCompletionFor(t, without, "e-ke-qe").Segments) != 0 || without.Recovery.Statistics.SegmentWork.Terms != 0 {
		t.Fatal("recovery ignored the disabled clitics option")
	}
}

type cancelAfterChecks struct {
	context.Context
	cancel    context.CancelFunc
	remaining int
}

func (c *cancelAfterChecks) Err() error {
	if c.remaining == 0 {
		c.cancel()
	} else {
		c.remaining--
	}
	return c.Context.Err()
}

func TestMissingSignContextCancellation(t *testing.T) {
	e := recoveryFixture(t)
	for _, checks := range []int{0, 5} {
		base, cancel := context.WithCancel(context.Background())
		ctx := &cancelAfterChecks{Context: base, cancel: cancel, remaining: checks}
		result := e.AnalyzeContext(ctx, AnalyzeRequest{Input: "a-?-ta"}).(AnalyzeResult)
		cancel()
		word := result.Words[0]
		stats := word.Recovery.Statistics
		if !result.Cancelled || word.Recovery.Status != "cancelled" || word.Statistics.Status != "cancelled" || stats.PendingCompletions == 0 || stats.ProcessedCompletions >= stats.UniqueCompletions {
			t.Fatalf("interrupted recovery was reported complete: %+v", stats)
		}
		if stats.ProcessedCompletions+stats.PendingCompletions != stats.UniqueCompletions || stats.CompletedCompletions+stats.PartialCompletions+stats.BlockedCompletions+stats.CancelledCompletions != stats.ProcessedCompletions {
			t.Fatal("cancelled/pending work accounting does not balance")
		}
	}
}

func TestMissingSignCachedPaginationMatchesDirect(t *testing.T) {
	e := statisticsFixture(t)
	request := AnalyzeRequest{Input: "?-ta pa-ta e-ke-qe *47", Options: Options{Clitics: true, PartOfSpeech: "all"}}
	full := e.AnalyzeFullContext(context.Background(), request)
	before, _ := json.Marshal(full)
	for _, limit := range []int{1, 2, 500, 1000} {
		for _, offset := range []int{-10, 0, 1, 4, 1000} {
			request.Options.Limit, request.Options.Offset = limit, offset
			direct := e.Analyze(request).(AnalyzeResult)
			page := PaginateRecoveryResult(full, request.Options)
			direct.ElapsedMs, page.ElapsedMs = 0, 0
			if !reflect.DeepEqual(page, direct) {
				got, _ := json.Marshal(page)
				want, _ := json.Marshal(direct)
				t.Fatalf("cached result differs from direct at limit=%d offset=%d\ngot: %s\nwant: %s", limit, offset, got, want)
			}
		}
	}
	after, _ := json.Marshal(full)
	if string(before) != string(after) {
		t.Fatal("pagination mutated shared cached slices")
	}
}

func TestMissingSignPaginationBeyondPublicLimit(t *testing.T) {
	e := &Engine{index: make(map[string][]uint32)}
	phones, ok := greekPhonemes("φύτα")
	if !ok {
		t.Fatal("fixture phonemes missing")
	}
	key := primaryKey(phones)
	for i := 0; i < 503; i++ {
		e.data.Forms = append(e.data.Forms, FormRecord{Form: "φύτα", Lemma: "φύτα", Key: fmt.Sprintf("fixture-%03d", i), Source: "Morpheus"})
		e.phones = append(e.phones, phones)
		e.index[key] = append(e.index[key], uint32(i))
	}
	request := AnalyzeRequest{Input: "?-ta", Options: Options{Limit: 1000}}
	first := e.Analyze(request).(AnalyzeResult).Words[0]
	request.Options.Offset = first.NextOffset
	second := e.Analyze(request).(AnalyzeResult).Words[0]
	if first.TotalMatches != 503 || len(first.Matches) != 500 || !first.HasMore || len(second.Matches) != 3 || second.HasMore || first.TotalLemmas != 503 {
		t.Fatal("recovery imposed a hidden limit before the lexical union was paginated")
	}
	for _, match := range append(append([]Match{}, first.Matches...), second.Matches...) {
		if len(match.RecoveryPaths) < 2 {
			t.Fatal("a result beyond a display limit lost a completed spelling")
		}
	}
}

func TestMissingSignNormalModeUnchanged(t *testing.T) {
	e := statisticsFixture(t)
	for _, input := range []string{"pa-ta", "ka?", "ka?-wo", "e-ke-qe", "*47", "a-??-ta"} {
		opts := Options{Limit: 2, Clitics: true, PartOfSpeech: "all"}
		direct := e.analyzeExactWordContext(context.Background(), input, opts, true)
		normal := e.Analyze(AnalyzeRequest{Input: input, Options: opts}).(AnalyzeResult).Words[0]
		opts.MissingSignMode = "none"
		explicit := e.Analyze(AnalyzeRequest{Input: input, Options: opts}).(AnalyzeResult).Words[0]
		if normal.Recovery != nil || explicit.Recovery != nil || !reflect.DeepEqual(normal, direct) || !reflect.DeepEqual(normal, explicit) {
			t.Fatalf("normal behavior changed for %q", input)
		}
		if RequestUsesRecovery(AnalyzeRequest{Input: input, Options: opts}) {
			t.Fatalf("normal word %q was routed to recovery cache", input)
		}
		raw, _ := json.Marshal(normal)
		if strings.Contains(string(raw), "\"recovery") {
			t.Fatal("normal API JSON acquired recovery fields")
		}
	}
	if !RequestUsesRecovery(AnalyzeRequest{Input: "pa-ta a-?-ta"}) || !RequestUsesRecovery(AnalyzeRequest{Input: "a-ta", Options: Options{MissingSignMode: "known"}}) {
		t.Fatal("recovery cache routing disagrees with engine mode detection")
	}
}
