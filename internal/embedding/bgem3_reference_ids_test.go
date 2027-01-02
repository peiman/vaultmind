package embedding

import (
	_ "embed"
	"encoding/json"
	"strings"
	"testing"

	"github.com/knights-analytics/hugot/backends"
	"github.com/knights-analytics/hugot/pipelines"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/bgem3-reference-ids.json
var bgem3ReferenceIDs []byte

type bgem3ReferenceFixture struct {
	Cases []struct {
		Text string   `json:"text"`
		IDs  []uint32 `json:"ids"`
	} `json:"cases"`
}

func TestBGEM3TokenIDsMatchReferenceCorpus(t *testing.T) {
	var fixture bgem3ReferenceFixture
	require.NoError(t, json.Unmarshal(bgem3ReferenceIDs, &fixture))
	raw := readBGEM3Tokenizer(t)
	tok := tokenizerWithMainOptions(t, raw)
	p := &pipelines.FeatureExtractionPipeline{BasePipeline: &backends.BasePipeline{
		Model: &backends.Model{Tokenizer: tok},
	}}
	require.NotEmpty(t, fixture.Cases)
	for _, tc := range fixture.Cases {
		batch := backends.NewBatch(1)
		err := preprocessBGEM3For(p)(batch, []string{tc.Text})
		require.Error(t, err)
		require.Len(t, batch.Input, 1)
		require.Equal(t, tc.IDs, batch.Input[0].TokenIDs, tc.Text)
		require.NoError(t, batch.Destroy())
	}
}

func TestBGEM3WhitespaceFoldPreservesOffsetsAndWords(t *testing.T) {
	raw := readBGEM3Tokenizer(t)
	e, err := NewSpanEmbedder(raw, BGEM3MaxTokens)
	require.NoError(t, err)
	text := "First line\nsecond line\n\nnew paragraph"
	spans, err := e.TokenSpans(text, 0)
	require.NoError(t, err)
	for _, span := range spans {
		require.LessOrEqual(t, span[1], len(text))
		piece := text[span[0]:span[1]]
		require.NotEmpty(t, strings.TrimSpace(piece))
		require.Equal(t, foldBGEM3Whitespace(piece), foldBGEM3Whitespace(text)[span[0]:span[1]])
	}

	batch := backends.NewBatch(1)
	defer func() { _ = batch.Destroy() }()
	backends.TokenizeInputs(batch, e.spanTok, []string{foldBGEM3Whitespace(text)})
	require.Len(t, batch.Input, 1)
	input := batch.Input[0]
	require.Equal(t, len(text), len(input.Raw))
	weights := make([]float32, len(input.Offsets))
	_, _, before, _ := alignQueryTokens(text, input.Offsets, weights, len(weights)-1)
	_, _, after, _ := alignQueryTokens(input.Raw, input.Offsets, weights, len(weights)-1)
	require.Equal(t, before, after)
	require.Equal(t, strings.Fields(text), after)
}

func TestBGEM3WhitespaceFoldKeepsByteLength(t *testing.T) {
	for _, text := range []string{"a\tb\r\nc", "å\n東京\tβ"} {
		require.Equal(t, len(text), len(foldBGEM3Whitespace(text)))
	}
}
