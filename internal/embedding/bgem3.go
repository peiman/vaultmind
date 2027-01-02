package embedding

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/knights-analytics/hugot"
	"github.com/knights-analytics/hugot/backends"
	"github.com/knights-analytics/hugot/pipelines"
	"github.com/rs/zerolog/log"
)

// BGEM3Output contains all three embedding types from a BGE-M3 forward pass.
//
// TokenWeights, TokenWord and Words are the query-token view used to choose
// salient terms. TokenWeights are per-position ReLU weights before vocab-id
// max-pooling, with the CLS position dropped so they line up with ColBERT.
// A sidecar pass does not fill them.
type BGEM3Output struct {
	Dense        []float32         // [1024] CLS-pooled, unit length
	Sparse       map[int32]float32 // vocab_id -> weight (non-zero only)
	ColBERT      [][]float32       // [seq_len-1][1024] per-token, unit length
	TokenWeights []float32
	TokenWord    []int
	Words        []string
	TokenOffsets [][2]int
}

// BGEM3Embedder produces dense, sparse, and ColBERT embeddings using BGE-M3.
type BGEM3Embedder struct {
	session   *hugot.Session
	pipeline  *pipelines.FeatureExtractionPipeline
	sparseW   []float32   // [1024] from sparse_linear.pt weight[0]
	sparseB   float32     // scalar bias
	colbertW  [][]float32 // [1024][1024] from colbert_linear.pt
	colbertB  []float32   // [1024] bias
	dims      int
	maxTokens int
	// preprocess tokenizes texts into a batch. In production it is
	// pipeline.Preprocess; tests substitute a fake so the token-fitting path
	// (#39) is exercisable without loading the 2.2GB model. It does not ask
	// for spans. spanTok is a second tokenizer that does, and only the
	// query bound reads it.
	preprocess func(*backends.PipelineBatch, []string) error
	spanTok    *backends.Tokenizer
	// memo makes a query text cost one forward pass however many lanes and
	// vaults ask for it (see queryMemo).
	memo queryMemo
	// sparseSpecials is CLS, SEP, PAD, and UNK (and BOS when distinct).
	// The shared tokenizer is not asked to fill a special-token mask.
	// Nil means a hand-built embedder: the sparse lane then keeps every
	// position, which is the pre-change behavior. NewBGEM3Embedder always
	// sets the map.
	sparseSpecials map[uint32]struct{}
}

// NewBGEM3Embedder creates a BGE-M3 embedder with all three heads.
func NewBGEM3Embedder(ctx context.Context, cfg HugotConfig) (*BGEM3Embedder, error) {
	// Download all model files (ONNX + weights + tokenizer)
	modelDir, err := DownloadBGEM3(cfg.CacheDir)
	if err != nil {
		return nil, fmt.Errorf("downloading BGE-M3: %w", err)
	}

	// Create hugot session (ORT if built with -tags ORT, pure Go otherwise)
	session, err := newBGEM3Session(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating hugot session: %w", err)
	}

	pipeline, err := session.NewPipeline(hugot.FeatureExtractionConfig{
		ModelPath: modelDir,
		Name:      "vaultmind-bgem3",
	})
	if err != nil {
		_ = session.Destroy()
		return nil, fmt.Errorf("creating BGE-M3 pipeline: %w", err)
	}

	// hugot sets the tokenizer's hard truncation to the model's
	// max_position_embeddings (8194 for bge-m3). But XLM-RoBERTa derives position
	// IDs with a padding_idx+1 offset, so a sequence of that full length indexes
	// PAST the position-embedding table and the ORT forward pass hangs (vaultmind#39
	// — a dense ~12k-token note wedged at the Gather node; the char/token pre-cut
	// added earlier reduced but did not eliminate it). Clamp the tokenizer's own
	// limit to a budget that sits safely below the positional
	// ceiling, so no input can reach the model oversized no matter which code path
	// builds the batch. This is the root-cause fix; the char/token pre-truncation in
	// preprocessWithinTokenLimit is now an optimization, not the sole safeguard.
	if pipeline.Model != nil {
		clampTokenizer(pipeline.Model.Tokenizer, cfg.MaxTokens)
	}

	// Load sparse head weights: Linear(1024, 1)
	sparseW, sparseB, err := LoadLinearWeights(filepath.Join(modelDir, "sparse_linear.pt"))
	if err != nil {
		_ = session.Destroy()
		return nil, fmt.Errorf("loading sparse weights: %w", err)
	}

	// Load ColBERT head weights: Linear(1024, 1024)
	colbertW, colbertB, err := LoadLinearWeights(filepath.Join(modelDir, "colbert_linear.pt"))
	if err != nil {
		_ = session.Destroy()
		return nil, fmt.Errorf("loading ColBERT weights: %w", err)
	}

	var sBias float32
	if len(sparseB) > 0 {
		sBias = sparseB[0]
	}

	spanTok, err := newQuerySpanTokenizer(modelDir, safeTokenizerLimit(cfg.MaxTokens))
	if err != nil {
		_ = session.Destroy()
		return nil, fmt.Errorf("loading query span tokenizer: %w", err)
	}
	specials, err := sparseSpecialsFromPipeline(pipeline)
	if err != nil {
		_ = session.Destroy()
		return nil, fmt.Errorf("reading sparse special token ids: %w", err)
	}

	log.Debug().Msg("bge-m3 embedder session created")
	return &BGEM3Embedder{
		session:        session,
		pipeline:       pipeline,
		sparseW:        sparseW[0], // [1][1024] -> [1024]
		sparseB:        sBias,
		colbertW:       colbertW,
		colbertB:       colbertB,
		dims:           cfg.Dims,
		maxTokens:      cfg.MaxTokens,
		preprocess:     preprocessBGEM3For(pipeline),
		spanTok:        spanTok,
		sparseSpecials: specials,
	}, nil
}

// sparseSpecialsFromPipeline reads the special-token ids without changing
// the shared tokenizer's options. A missing tokenizer is an error: the
// sparse lane must not silently keep CLS, SEP, PAD, and UNK.
func sparseSpecialsFromPipeline(p *pipelines.FeatureExtractionPipeline) (map[uint32]struct{}, error) {
	if p == nil || p.Model == nil || p.Model.Tokenizer == nil ||
		p.Model.Tokenizer.GoTokenizer == nil || p.Model.Tokenizer.GoTokenizer.Tokenizer == nil {
		return nil, fmt.Errorf("BGE-M3 tokenizer is missing")
	}
	return sparseSpecialIDs(p.Model.Tokenizer.GoTokenizer.Tokenizer)
}

// Embed returns the dense embedding (Embedder interface compatibility).
func (e *BGEM3Embedder) Embed(ctx context.Context, text string) ([]float32, error) {
	out, err := e.EmbedFull(ctx, text)
	if err != nil {
		return nil, err
	}
	return out.Dense, nil
}

// EmbedBatch returns dense embeddings (Embedder interface compatibility).
func (e *BGEM3Embedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	outputs, err := e.EmbedFullBatch(ctx, texts)
	if err != nil {
		return nil, err
	}
	result := make([][]float32, len(outputs))
	for i, out := range outputs {
		result[i] = out.Dense
	}
	return result, nil
}

// Dims returns the embedding dimensionality (1024).
func (e *BGEM3Embedder) Dims() int { return e.dims }

// Close releases the hugot session.
func (e *BGEM3Embedder) Close() error {
	if e.session != nil {
		return e.session.Destroy()
	}
	return nil
}

// EmbedFull produces all three embedding types for a single text. The same
// text is computed once while remembered: every retrieval lane calls this
// for the query, and each wants a different one of the three outputs.
func (e *BGEM3Embedder) EmbedFull(ctx context.Context, text string) (*BGEM3Output, error) {
	return e.memo.get(text, func() (*BGEM3Output, error) {
		outputs, err := e.EmbedFullBatch(ctx, []string{text})
		if err != nil {
			return nil, err
		}
		if len(outputs) == 0 {
			return nil, fmt.Errorf("empty BGE-M3 output")
		}
		return outputs[0], nil
	})
}

// EmbedFullBatch produces all three embedding types for multiple texts.
// Bypasses hugot's Postprocess to access raw per-token hidden states.
func (e *BGEM3Embedder) EmbedFullBatch(ctx context.Context, texts []string) ([]*BGEM3Output, error) {
	if err := checkBGEM3Batch(texts); err != nil {
		return nil, err
	}
	// Tokenize into a batch, GUARANTEEING no input exceeds the model's token limit
	// before the (hang-prone) ONNX forward pass — see preprocessWithinTokenLimit
	// (#39). Skip Postprocess (mean-pool) so the heads see raw per-token states.
	batch, err := e.preprocessWithinTokenLimit(texts)
	if err != nil {
		return nil, err
	}
	defer func() { _ = batch.Destroy() }()

	if err := forwardOn(ctx, e.pipeline, batch); err != nil {
		return nil, fmt.Errorf("forward pass: %w", err)
	}

	// batch.OutputValues[0] is the raw last_hidden_state: [batch][seq_len][1024]
	rawOutput := batch.OutputValues[0]
	hiddenStates, ok := rawOutput.([][][]float32)
	if !ok {
		return nil, fmt.Errorf("expected [][][]float32 from ONNX output, got %T", rawOutput)
	}

	// Apply three heads to each input
	outputs := make([]*BGEM3Output, len(texts))
	for i, hidden := range hiddenStates {
		tokenIDs := batch.Input[i].TokenIDs
		// The shared tokenizer is not asked for a special-token mask: that
		// option stays off so note and query ids stay byte-identical
		// (vaultmind#279). The sparse lane builds its own mask from the
		// token ids and the tokenizer's special-token map.
		specialMask := sparseMaskFromTokenIDs(tokenIDs, e.sparseSpecials)

		sparse, pos := sparseFromForward(hidden, tokenIDs, specialMask, e.sparseW, e.sparseB)
		out := &BGEM3Output{
			Dense:   DenseHead(hidden),
			Sparse:  sparse,
			ColBERT: ColBERTHead(hidden, e.colbertW, e.colbertB),
		}
		colbertLen := 0
		if out.ColBERT != nil {
			colbertLen = len(out.ColBERT)
		}
		// Offsets index the string the tokenizer saw (Input.Raw), which is
		// the fitted text when the token limit shortened it.
		raw := ""
		var offsets [][2]uint
		if i < len(batch.Input) {
			raw = batch.Input[i].Raw
			offsets = batch.Input[i].Offsets
		}
		out.TokenWeights, out.TokenWord, out.Words, out.TokenOffsets = alignQueryTokens(raw, offsets, pos, colbertLen)
		outputs[i] = out
	}

	return outputs, nil
}

// preprocessWithinTokenLimit tokenizes texts into a batch, guaranteeing no input
// exceeds maxTokens before the (hang-prone) ONNX forward pass. hugot's Rust
// tokenizer does NOT truncate to the model limit (only the pure-Go one sets
// MaxLen), so a note above max_position_embeddings would otherwise reach ORT as
// an oversized tensor and hang — vaultmind#39. A character estimate
// (TruncateForEmbedding) cannot guarantee the cap for dense content (code /
// markdown / non-English tokenize below the assumed chars/token), so we measure
// the ACTUAL token count from a cheap tokenization pass and shrink any over-limit
// text by its observed chars/token ratio, looping until every input fits. A
// halving fallback guarantees termination. The common case (already within limit)
// is a single Preprocess — no added cost.
func (e *BGEM3Embedder) preprocessWithinTokenLimit(texts []string) (*backends.PipelineBatch, error) {
	fitted, err := fitTextsWithinTokenLimit(texts, e.maxTokens, e.tokenCounts)
	if err != nil {
		return nil, err
	}
	batch := backends.NewBatch(len(fitted))
	if err := e.preprocess(batch, fitted); err != nil {
		_ = batch.Destroy()
		return nil, fmt.Errorf("preprocessing: %w", err)
	}
	return batch, nil
}

// clampTokenizer bounds the tokenizer's hard truncation to a length the bge-m3
// model can embed without indexing past its position embeddings (vaultmind#39).
// hugot defaults MaxAllowedTokens to the model's max_position_embeddings, which for
// bge-m3 is two tokens past the usable positional ceiling. No-op on a nil tokenizer.
func clampTokenizer(tok *backends.Tokenizer, configured int) {
	if tok == nil {
		return
	}
	tok.MaxAllowedTokens = safeTokenizerLimit(configured)
}

// safeTokenizerLimit resolves the limit to clamp the bge-m3 tokenizer to. A
// caller-supplied budget is honored only when it is positive AND already within
// BGEM3MaxTokens; anything else — including the "0 = no truncation" default this
// model cannot satisfy, or a value above the safe ceiling — falls back to
// BGEM3MaxTokens, so an oversized note can never reach the forward oversized.
func safeTokenizerLimit(configured int) int {
	if configured > 0 && configured < BGEM3MaxTokens {
		return configured
	}
	return BGEM3MaxTokens
}

// tokenCounts tokenizes texts and returns each one's token count (via a throwaway
// batch). This is the model-bound step fitTextsWithinTokenLimit calls; injecting
// e.preprocess lets tests substitute a fake so the fit path needs no model.
func (e *BGEM3Embedder) tokenCounts(texts []string) ([]int, error) {
	batch := backends.NewBatch(len(texts))
	defer func() { _ = batch.Destroy() }()
	if err := e.preprocess(batch, texts); err != nil {
		return nil, fmt.Errorf("preprocessing: %w", err)
	}
	counts := make([]int, len(texts))
	for i := range texts {
		counts[i] = len(batch.Input[i].TokenIDs)
	}
	return counts, nil
}

// fitTextsWithinTokenLimit shrinks each text until its tokenized length (per
// countTokens) is <= maxTokens, looping with shrinkTowardTokenBudget's halving
// fallback so it always terminates. countTokens is injected, so the loop is
// model-free unit-testable. Returns the within-limit texts, or an error if it
// cannot converge within hardCap (a pathological maxTokens below the tokenizer's
// special-token floor).
func fitTextsWithinTokenLimit(texts []string, maxTokens int, countTokens func([]string) ([]int, error)) ([]string, error) {
	work := make([]string, len(texts))
	for i, t := range texts {
		work[i] = t
		if maxTokens > 0 {
			work[i] = TruncateForEmbedding(t, maxTokens) // cheap first cut by char estimate
		}
	}
	if maxTokens <= 0 {
		return work, nil
	}
	const hardCap = 16 // halving 16x reduces any input to ~0 — convergence guaranteed well before
	for iter := 0; ; iter++ {
		counts, err := countTokens(work)
		if err != nil {
			return nil, err
		}
		over := false
		for i := range work {
			if counts[i] <= maxTokens {
				continue
			}
			over = true
			work[i] = shrinkTowardTokenBudget(work[i], counts[i], maxTokens, iter)
		}
		if !over {
			return work, nil
		}
		if iter >= hardCap {
			return nil, fmt.Errorf("could not fit input within %d tokens after %d attempts", maxTokens, hardCap)
		}
	}
}

// shrinkTowardTokenBudget shortens text toward maxTokens. Early iterations shrink
// proportionally using the MEASURED chars/token ratio (with a 10% margin) so it
// converges in one or two passes for real content; as a guaranteed-converging
// fallback it halves, so the loop always terminates even on pathological input.
func shrinkTowardTokenBudget(text string, tokenCount, maxTokens, iter int) string {
	if iter < 4 && tokenCount > 0 {
		ratio := float64(len(text)) / float64(tokenCount) // measured chars per token
		target := int(float64(maxTokens) * ratio * 0.9)   // 10% margin under the limit
		if target > 0 && target < len(text) {
			return truncateToChars(text, target)
		}
	}
	return truncateToChars(text, len(text)/2) // monotone shrink → guaranteed convergence
}

// EmbedSparse produces only the sparse embedding (used by SparseRetriever).
func (e *BGEM3Embedder) EmbedSparse(ctx context.Context, text string) (map[int32]float32, error) {
	out, err := e.EmbedFull(ctx, text)
	if err != nil {
		return nil, err
	}
	return out.Sparse, nil
}

// AnalyzeQuery returns the per-token weights of the one forward pass for text.
// The caller embeds that same string afterwards, and the memo makes it one pass.
// Word spans come from the query-only tokenizer. A span-read failure leaves
// the forward-pass weights in place and does not fail the query. Those weights
// already have CLS, SEP, PAD, and UNK zeroed.
func (e *BGEM3Embedder) AnalyzeQuery(ctx context.Context, text string) (QueryTokens, error) {
	out, err := e.EmbedFull(ctx, text)
	if err != nil {
		return QueryTokens{}, err
	}
	q := QueryTokens{Weights: out.TokenWeights, Word: out.TokenWord, Words: out.Words, Offsets: out.TokenOffsets}
	if offsets, _, spanErr := e.queryAnnotations(text); spanErr == nil {
		q.Words, q.Word, q.Offsets = alignSalientSpans(text, offsets, q.Weights)
	}
	return q, nil
}

// TokenSpans reports content-token byte spans for text without a forward
// pass. The read uses the query-only tokenizer, pre-cut to the span window
// for forwardTokens (the bound in use, not the model cap). forwardTokens <= 0
// reads the whole string. The special mask only skips CLS and SEP. Spans are
// clamped to that window: the tokenizer can report an end a few bytes past
// the string it saw, and the cut must stay inside the prefix that was
// tokenized. An empty content list is a non-nil slice, so the caller can
// tell "tokenized, nothing" from a tokenizer error. The model clamp in
// preprocessWithinTokenLimit is what keeps an oversized note from hanging.
func (e *BGEM3Embedder) TokenSpans(text string, forwardTokens int) ([][2]int, error) {
	if e == nil || e.spanTok == nil {
		return nil, fmt.Errorf("tokenizer unavailable")
	}
	window := querySpanWindow(text, forwardTokens)
	offsets, special, err := tokenizeSpanWindow(e.spanTok, window)
	if err != nil {
		return nil, err
	}
	spans := contentTokenSpans(offsets, special)
	if spans == nil {
		spans = [][2]int{}
	}
	return clampSpans(window, spans), nil
}

// EmbedColBERT produces only the ColBERT per-token embeddings (used by ColBERTRetriever).
func (e *BGEM3Embedder) EmbedColBERT(ctx context.Context, text string) ([][]float32, error) {
	out, err := e.EmbedFull(ctx, text)
	if err != nil {
		return nil, err
	}
	return out.ColBERT, nil
}
