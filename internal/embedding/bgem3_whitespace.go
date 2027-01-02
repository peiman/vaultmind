package embedding

import "strings"

// bgem3Whitespace maps the whitespace bytes BGE-M3's own normalizer folds to a
// space. The Go tokenizer skips that normalizer step and would turn each of
// them into <unk> (vaultmind#498). One byte becomes one byte, so token offsets
// stay valid on the original text.
var bgem3Whitespace = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ")

func foldBGEM3Whitespace(text string) string { return bgem3Whitespace.Replace(text) }

func foldBGEM3WhitespaceAll(texts []string) []string {
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = foldBGEM3Whitespace(text)
	}
	return out
}
