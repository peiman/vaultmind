package embedding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareParity(t *testing.T) {
	baseline := paritySnapshot{Notes: []parityNote{{
		Path: "note.md", Dense: []float32{1, 0},
		Sparse: map[int32]float32{7: 0.5}, ColBERT: [][]float32{{1, 2}},
	}}}
	candidate := paritySnapshot{Notes: []parityNote{{
		Path: "note.md", Dense: []float32{1, 0.00005},
		Sparse: map[int32]float32{7: 0.50005}, ColBERT: [][]float32{{1, 2.00005}},
	}}}

	report, err := compareParity(baseline, candidate)
	require.NoError(t, err)
	require.Len(t, report.Notes, 1)
	assert.InDelta(t, 1, report.Summary.MinDenseCosine, 1e-8)
	assert.InDelta(t, 0.00005, report.Summary.MaxDenseAbsDiff, 1e-7)
	assert.True(t, report.Summary.SparseKeySetsEqual)
	assert.InDelta(t, 0.00005, report.Summary.MaxSparseWeightDiff, 1e-7)
	assert.True(t, report.Summary.ColBERTTokenCountsEqual)
	assert.InDelta(t, 0.00005, report.Summary.MaxColBERTAbsDiff, 1e-7)
	assert.Empty(t, parityViolations(report))
}

func TestCompareParityFlagsSparseTokenMismatch(t *testing.T) {
	baseline := paritySnapshot{Notes: []parityNote{{Path: "note.md", Dense: []float32{1}, Sparse: map[int32]float32{7: 1}}}}
	candidate := paritySnapshot{Notes: []parityNote{{Path: "note.md", Dense: []float32{1}, Sparse: map[int32]float32{8: 1}}}}

	report, err := compareParity(baseline, candidate)
	require.NoError(t, err)
	assert.False(t, report.Notes[0].SparseKeySetEqual)
	assert.NotEmpty(t, parityViolations(report))
}
