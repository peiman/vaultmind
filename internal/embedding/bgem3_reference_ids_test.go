package embedding

import (
	_ "embed"
	"encoding/json"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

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
		err := preprocessFor(p)(batch, []string{tc.Text})
		require.Error(t, err)
		require.Len(t, batch.Input, 1)
		require.Equal(t, tc.IDs, batch.Input[0].TokenIDs, tc.Text)
		require.NoError(t, batch.Destroy())
	}
}

// Spans index the text the caller passed, not the normalized text, so a fold
// that changes byte lengths must still give ranges on rune boundaries.
func TestBGEM3SpansIndexTheOriginalText(t *testing.T) {
	e, err := NewSpanEmbedder(readBGEM3Tokenizer(t), BGEM3MaxTokens)
	require.NoError(t, err)
	for _, text := range []string{
		"First line\nsecond line\n\nnew paragraph",
		"a\tb\r\nc",
		"x² + y² … 5 µm, ½ cup",
		"ﬁnal ﬂow ＡＢＣ １２３",
		"𝐛𝐨𝐥𝐝 and 𝘪𝘵𝘢𝘭𝘪𝘤 letters",
	} {
		spans, err := e.TokenSpans(text, 0)
		require.NoError(t, err)
		require.NotEmpty(t, spans, text)
		last := 0
		pieces := ""
		covered := make([]bool, len(text))
		for _, span := range spans {
			require.LessOrEqual(t, last, span[0], text)
			require.LessOrEqual(t, span[0], span[1], text)
			require.LessOrEqual(t, span[1], len(text), text)
			require.True(t, utf8.ValidString(text[span[0]:span[1]]), "%q cut inside a rune: %v", text, span)
			last = span[0]
			pieces += strings.TrimSpace(text[span[0]:span[1]])
			for i := span[0]; i < span[1]; i++ {
				covered[i] = true
			}
		}
		if len(text) == utf8.RuneCountInString(text) {
			require.Equal(t, strings.Join(strings.Fields(text), ""), pieces, "plain text is split once, with no overlap")
		}
		for i, r := range text {
			if !unicode.IsSpace(r) {
				require.True(t, covered[i], "%q: no span covers %q at byte %d", text, r, i)
			}
		}
	}
}

// BGE-M3 puts the space before a word inside that word's token, so a token's
// range starts on the space. Every word must still get its tokens, or the
// salient-word pick for a long query never sees it.
func TestBGEM3EveryQueryWordGetsATokenFromTheRealTokenizer(t *testing.T) {
	tok, err := querySpanTokenizerFromBytes(readBGEM3Tokenizer(t), BGEM3MaxTokens)
	require.NoError(t, err)
	for _, text := range []string{
		"how does spreading activation decay in memory over time when the agent sleeps",
		"first line\nsecond  line\n\nuse ⅓ cup",
		"東京都庁は新宿区 にあります",
	} {
		offsets, _, err := tokenizeSpanWindow(tok, text)
		require.NoError(t, err)
		words, tokenWord := alignTokenWords(text, offsets)
		require.Equal(t, strings.Fields(text), words)
		seen := make([]bool, len(words))
		for _, w := range tokenWord {
			if w >= 0 {
				seen[w] = true
			}
		}
		for i, word := range words {
			require.True(t, seen[i], "no token maps to %q in %q", word, text)
		}
	}
}
