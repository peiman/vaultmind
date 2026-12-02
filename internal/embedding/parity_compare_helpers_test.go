package embedding

import (
	"fmt"
	"math"
	"strings"
)

const (
	parityMinDenseCosine = 0.9999
	parityMaxSparseDiff  = 1e-4
	parityMaxColBERTDiff = 1e-4
)

type paritySnapshot struct {
	Backend string       `json:"backend"`
	Notes   []parityNote `json:"notes"`
}

type parityNote struct {
	Path    string            `json:"path"`
	Dense   []float32         `json:"dense"`
	Sparse  map[int32]float32 `json:"sparse"`
	ColBERT [][]float32       `json:"colbert"`
}

type parityNoteMetrics struct {
	Path                   string
	DenseCosine            float64
	DenseMaxAbsDiff        float64
	SparseKeySetEqual      bool
	SparseMaxWeightDiff    float64
	ColBERTTokenCountEqual bool
	ColBERTMaxAbsDiff      float64
}

type paritySummary struct {
	Notes                   int
	MinDenseCosine          float64
	MaxDenseAbsDiff         float64
	SparseKeySetsEqual      bool
	MaxSparseWeightDiff     float64
	ColBERTTokenCountsEqual bool
	MaxColBERTAbsDiff       float64
}

type parityReport struct {
	Notes   []parityNoteMetrics
	Summary paritySummary
}

func compareParity(baseline, candidate paritySnapshot) (parityReport, error) {
	if len(baseline.Notes) != len(candidate.Notes) {
		return parityReport{}, fmt.Errorf("note count differs: baseline=%d candidate=%d", len(baseline.Notes), len(candidate.Notes))
	}
	if _, err := indexParityNotes(baseline.Notes); err != nil {
		return parityReport{}, fmt.Errorf("baseline: %w", err)
	}
	candidates, err := indexParityNotes(candidate.Notes)
	if err != nil {
		return parityReport{}, fmt.Errorf("candidate: %w", err)
	}
	report := newParityReport(len(baseline.Notes))
	for _, want := range baseline.Notes {
		got, ok := candidates[want.Path]
		if !ok {
			return parityReport{}, fmt.Errorf("candidate is missing %q", want.Path)
		}
		metrics, metricErr := compareParityNote(want, got)
		if metricErr != nil {
			return parityReport{}, fmt.Errorf("%s: %w", want.Path, metricErr)
		}
		report.Notes = append(report.Notes, metrics)
		foldParityMetrics(&report.Summary, metrics)
	}
	return report, nil
}

func indexParityNotes(notes []parityNote) (map[string]parityNote, error) {
	indexed := make(map[string]parityNote, len(notes))
	for _, note := range notes {
		if note.Path == "" {
			return nil, fmt.Errorf("note has an empty path")
		}
		if _, exists := indexed[note.Path]; exists {
			return nil, fmt.Errorf("duplicate note path %q", note.Path)
		}
		indexed[note.Path] = note
	}
	return indexed, nil
}

func newParityReport(notes int) parityReport {
	minimum := 1.0
	if notes > 0 {
		minimum = math.Inf(1)
	}
	return parityReport{Summary: paritySummary{
		Notes: notes, MinDenseCosine: minimum,
		SparseKeySetsEqual: true, ColBERTTokenCountsEqual: true,
	}}
}

func compareParityNote(want, got parityNote) (parityNoteMetrics, error) {
	cosine, denseDiff, err := denseParity(want.Dense, got.Dense)
	if err != nil {
		return parityNoteMetrics{}, err
	}
	sparseKeys, sparseDiff := sparseParity(want.Sparse, got.Sparse)
	colbertTokens, colbertDiff, err := colbertParity(want.ColBERT, got.ColBERT)
	if err != nil {
		return parityNoteMetrics{}, err
	}
	return parityNoteMetrics{
		Path: want.Path, DenseCosine: cosine, DenseMaxAbsDiff: denseDiff,
		SparseKeySetEqual: sparseKeys, SparseMaxWeightDiff: sparseDiff,
		ColBERTTokenCountEqual: colbertTokens, ColBERTMaxAbsDiff: colbertDiff,
	}, nil
}

func denseParity(want, got []float32) (float64, float64, error) {
	if len(want) != len(got) {
		return 0, 0, fmt.Errorf("dense dimensions differ: baseline=%d candidate=%d", len(want), len(got))
	}
	var dot, wantNorm, gotNorm float64
	for i := range want {
		w, g := float64(want[i]), float64(got[i])
		dot += w * g
		wantNorm += w * w
		gotNorm += g * g
	}
	if wantNorm == 0 || gotNorm == 0 {
		if wantNorm == gotNorm {
			return 1, maxAbs(want, got), nil
		}
		return 0, maxAbs(want, got), nil
	}
	return dot / math.Sqrt(wantNorm*gotNorm), maxAbs(want, got), nil
}

func maxAbs(want, got []float32) float64 {
	maximum := 0.0
	for i := range want {
		difference := math.Abs(float64(want[i]) - float64(got[i]))
		maximum = math.Max(maximum, difference)
	}
	return maximum
}

func sparseParity(want, got map[int32]float32) (bool, float64) {
	equal := len(want) == len(got)
	maximum := 0.0
	for token, weight := range want {
		other, exists := got[token]
		equal = equal && exists
		maximum = math.Max(maximum, math.Abs(float64(weight)-float64(other)))
	}
	for token, weight := range got {
		if _, exists := want[token]; !exists {
			equal = false
			maximum = math.Max(maximum, math.Abs(float64(weight)))
		}
	}
	return equal, maximum
}

func colbertParity(want, got [][]float32) (bool, float64, error) {
	equal := len(want) == len(got)
	maximum := 0.0
	compared := min(len(want), len(got))
	for token := 0; token < compared; token++ {
		if len(want[token]) != len(got[token]) {
			return false, 0, fmt.Errorf("ColBERT dimensions differ at token %d: baseline=%d candidate=%d", token, len(want[token]), len(got[token]))
		}
		maximum = math.Max(maximum, maxAbs(want[token], got[token]))
	}
	return equal, maximum, nil
}

func foldParityMetrics(summary *paritySummary, note parityNoteMetrics) {
	summary.MinDenseCosine = math.Min(summary.MinDenseCosine, note.DenseCosine)
	summary.MaxDenseAbsDiff = math.Max(summary.MaxDenseAbsDiff, note.DenseMaxAbsDiff)
	summary.SparseKeySetsEqual = summary.SparseKeySetsEqual && note.SparseKeySetEqual
	summary.MaxSparseWeightDiff = math.Max(summary.MaxSparseWeightDiff, note.SparseMaxWeightDiff)
	summary.ColBERTTokenCountsEqual = summary.ColBERTTokenCountsEqual && note.ColBERTTokenCountEqual
	summary.MaxColBERTAbsDiff = math.Max(summary.MaxColBERTAbsDiff, note.ColBERTMaxAbsDiff)
}

func parityViolations(report parityReport) []string {
	var violations []string
	for _, note := range report.Notes {
		if note.DenseCosine < parityMinDenseCosine {
			violations = append(violations, fmt.Sprintf("%s dense cosine %.9f < %.4f", note.Path, note.DenseCosine, parityMinDenseCosine))
		}
		if !note.SparseKeySetEqual || note.SparseMaxWeightDiff > parityMaxSparseDiff {
			violations = append(violations, fmt.Sprintf("%s sparse keys=%t max diff %.9g", note.Path, note.SparseKeySetEqual, note.SparseMaxWeightDiff))
		}
		if !note.ColBERTTokenCountEqual || note.ColBERTMaxAbsDiff > parityMaxColBERTDiff {
			violations = append(violations, fmt.Sprintf("%s ColBERT tokens=%t max diff %.9g", note.Path, note.ColBERTTokenCountEqual, note.ColBERTMaxAbsDiff))
		}
	}
	return violations
}

func formatParityReport(report parityReport) string {
	var out strings.Builder
	out.WriteString("note\tdense_cosine\tdense_max_abs\tsparse_keys_equal\tsparse_max_abs\tcolbert_tokens_equal\tcolbert_max_abs\n")
	for _, note := range report.Notes {
		fmt.Fprintf(&out, "%s\t%.9f\t%.9g\t%t\t%.9g\t%t\t%.9g\n", note.Path, note.DenseCosine, note.DenseMaxAbsDiff, note.SparseKeySetEqual, note.SparseMaxWeightDiff, note.ColBERTTokenCountEqual, note.ColBERTMaxAbsDiff)
	}
	s := report.Summary
	fmt.Fprintf(&out, "SUMMARY n=%d min_dense_cosine=%.9f max_dense_abs=%.9g sparse_keys_equal=%t max_sparse_abs=%.9g colbert_tokens_equal=%t max_colbert_abs=%.9g", s.Notes, s.MinDenseCosine, s.MaxDenseAbsDiff, s.SparseKeySetsEqual, s.MaxSparseWeightDiff, s.ColBERTTokenCountsEqual, s.MaxColBERTAbsDiff)
	return out.String()
}
