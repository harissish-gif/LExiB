package engine

// WordStatistics counts the dictionary candidates actually visited by one
// analysis, before the result display limit. ComputedForms counts distinct
// candidate phoneme strings, not a Cartesian product of diagram alternatives.
// CheckedWords distinguishes original Unicode surface forms (including accents);
// CheckedEntries also counts different lemma records and source duplicates.
type WordStatistics struct {
	Status              string `json:"status"`
	SearchKeys          int    `json:"searchKeys"`
	ComputedForms       int    `json:"computedForms"`
	CheckedWords        int    `json:"checkedWords"`
	CheckedEntries      int    `json:"checkedEntries"`
	MatchedForms        int    `json:"matchedForms"`
	MatchedWords        int    `json:"matchedWords"`
	MatchedEntries      int    `json:"matchedEntries"`
	DoubtfulEntries     int    `json:"doubtfulEntries"`
	DisplayedEntries    int    `json:"displayedEntries"`
	CandidateEntries    int    `json:"candidateEntries"`
	ExcludedEntries     int    `json:"excludedEntries"`
	UnclassifiedEntries int    `json:"unclassifiedEntries"`
}

// AnalysisStatistics sums work on original input terms. A candidate encountered
// in two terms contributes twice. Speculative clitic segment analyses have their
// own WordStatistics and are deliberately outside these totals.
type AnalysisStatistics struct {
	Terms               int `json:"terms"`
	CompletedTerms      int `json:"completedTerms"`
	PartialTerms        int `json:"partialTerms"`
	BlockedTerms        int `json:"blockedTerms"`
	CancelledTerms      int `json:"cancelledTerms,omitempty"`
	ComputedForms       int `json:"computedForms"`
	CheckedWords        int `json:"checkedWords"`
	CheckedEntries      int `json:"checkedEntries"`
	MatchedWords        int `json:"matchedWords"`
	MatchedEntries      int `json:"matchedEntries"`
	DoubtfulEntries     int `json:"doubtfulEntries"`
	CandidateEntries    int `json:"candidateEntries"`
	ExcludedEntries     int `json:"excludedEntries"`
	UnclassifiedEntries int `json:"unclassifiedEntries"`
}

func (s *AnalysisStatistics) add(word WordStatistics) {
	s.Terms++
	switch word.Status {
	case "complete":
		s.CompletedTerms++
	case "partial":
		s.PartialTerms++
	case "blocked":
		s.BlockedTerms++
	case "cancelled":
		s.CancelledTerms++
	}
	s.ComputedForms += word.ComputedForms
	s.CheckedWords += word.CheckedWords
	s.CheckedEntries += word.CheckedEntries
	s.MatchedWords += word.MatchedWords
	s.MatchedEntries += word.MatchedEntries
	s.DoubtfulEntries += word.DoubtfulEntries
	s.CandidateEntries += word.CandidateEntries
	s.ExcludedEntries += word.ExcludedEntries
	s.UnclassifiedEntries += word.UnclassifiedEntries
}
