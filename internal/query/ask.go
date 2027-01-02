package query

import (
	"context"
	"errors"

	"github.com/peiman/vaultmind/internal/embedding"
	"github.com/peiman/vaultmind/internal/graph"
	"github.com/peiman/vaultmind/internal/index"
	"github.com/peiman/vaultmind/internal/memory"
	"github.com/peiman/vaultmind/internal/noisefloor"
	"github.com/peiman/vaultmind/internal/retrieval"
	"github.com/rs/zerolog/log"
)

// AskConfig holds parameters for the Ask compound operation.
type AskConfig struct {
	Query            string
	Budget           int
	MaxItems         int
	SearchLimit      int
	ActivationScores map[string]float64
	// Embedder is optional. When non-nil, raw cosine similarities are computed
	// and used for spreading activation scoring via ActivationFunc.
	Embedder embedding.Embedder
	// ActivationFunc optionally recomputes activation scores after similarities
	// are known. When provided and similarities are available, the returned
	// scores replace ActivationScores for context-pack sorting. This enables
	// spreading activation without coupling query to the experiment package.
	ActivationFunc func(similarities map[string]float64) map[string]float64
	// NoiseFloor is the vault's noise-floor N (the cosine an off-topic query gets
	// to any note). When HasNoiseFloor is true and cosine similarities are
	// available, the top-hit confidence is derived honestly from N and the
	// dispersion below (see internal/noisefloor) instead of the legacy RRF gap.
	NoiseFloor float64
	// NoiseFloorSigma is the vault's note-to-note cosine dispersion σ — the scale
	// for z = (top_cosine − N)/σ. The caller passes a measured, clamped σ; when
	// zero/unset, Ask falls back to the embedder's DefaultDispersion.
	NoiseFloorSigma float64
	HasNoiseFloor   bool
	// VaultLowContrast marks a tight vault (high note-to-note μ) where even
	// correct top hits read "weak". Surfaced on the result so the formatter can
	// explain a weak label rather than let an agent misread it as "irrelevant".
	VaultLowContrast bool
	// SuppressOnNoMatch is the recall floor: when the top hit lands at/below the
	// noise floor (no_match), Ask returns before the context pack and the access
	// fan-out — so an ambient recall on an off-domain prompt neither injects
	// noise nor reinforces the irrelevant note it happened to surface. Opt-in
	// (the recall hook sets it); interactive ask leaves it false.
	SuppressOnNoMatch bool
	// PointersOnly and JSONOutput describe the OUTPUT MODE, which is what
	// decides whether text actually reached the caller. Without them the access
	// ledger inferred delivery from `Target.Body != ""` — that is packHasText,
	// not delivery: under --pointers-only the pack is assembled and withheld at
	// render, so every row was marked delivered for a command that handed over
	// nothing. See AskResult.DeliveredTo.
	PointersOnly bool
	JSONOutput   bool

	// ExcerptTokens caps a per-item excerpt used when a whole note body will not
	// fit the remaining budget. 0 keeps the released all-or-nothing packing,
	// where such an item contributes no text and the pack still counts it —
	// which is how a hook reports "3 items" while delivering only titles.
	ExcerptTokens int

	// ShownBefore names notes whose text this conversation received recently.
	// They stay in the pack as titles (see memory.ContextItem.ShownBefore);
	// their text is not sent again and their access is not a delivered read.
	ShownBefore map[string]bool

	// QueryForwardTokens bounds the text of one forward pass. 0 leaves it
	// unchanged. The library zero is off; the CLI default lives in the registry.
	QueryForwardTokens int
	// QuerySalientTerms is how many highest-weight tokens and words ColBERT
	// and FTS use from that pass. 0 leaves those lanes on the embedded text.
	QuerySalientTerms int

	// IncludeDrafts lets the context pack deliver a status:draft neighbor.
	// Ranking reads the same choice from the retriever's SearchFilters.
	// Zero excludes. The top hit is a ranked note, so a draft reaches it
	// only when that ranking also opted in.
	IncludeDrafts bool
}

// AskResult is the combined output of a search + context-pack operation.
// RetrievalMode reports which retriever lane actually ran ("hybrid" when
// embeddings exist and were used, "keyword" when ask fell back to FTS-only).
// Set by the caller after Ask returns, since Ask itself does not know which
// retriever it was handed — the caller (cmd/ask.go) has that signal.
// Surfacing it in the JSON envelope lets agent consumers detect keyword-only
// fallback programmatically (the human-readable hint prints on stdout and
// isn't available via --json).
//
// TopHitConfidence is one of "strong" | "moderate" | "weak" | "no_match" | "".
// Its PRIMARY derivation is the band-normalized relevance RelevanceZ =
// (TopHitCosine − NoiseFloor)/NoiseFloorSigma (see internal/noisefloor and
// NoiseFloorApplied below): z measures how many vault-σ the top hit clears the
// off-topic noise floor by — which is the question the agent is actually asking,
// expressed on a scale that transfers across vault tightness. When no noise
// floor is available (HasNoiseFloor false), it FALLS BACK to the RRF-gap
// heuristic (computeTopHitConfidenceRRFGap), which measures candidate
// separation, not relevance, and so never yields "no_match". Read
// NoiseFloorApplied to tell the two apart.
type AskResult struct {
	Query            string                    `json:"query"`
	TopHits          []retrieval.ScoredResult  `json:"top_hits"`
	Context          *memory.ContextPackResult `json:"context,omitempty"`
	RetrievalMode    string                    `json:"retrieval_mode,omitempty"`
	TopHitConfidence string                    `json:"top_hit_confidence,omitempty"`
	Similarities     map[string]float64        `json:"-"` // raw cosine similarities (not serialized)
	// Noise-floor relevance (populated when HasNoiseFloor + similarities exist).
	// TopHitCosine is the raw cosine of the query against the top hit; NoiseFloor
	// is N; NoiseFloorSigma is σ; RelevanceZ = (TopHitCosine − N)/σ is the label's
	// derivation; RelevanceR = TopHitCosine − N is the raw cosine margin, kept for
	// agents that want the un-normalized number. All surfaced so an agent sees the
	// real values, not just the tier word.
	// NoiseFloorApplied is true when TopHitConfidence was derived from the
	// noise-floor relevance (not the RRF-gap fallback). The formatter uses it to
	// print honest "nothing relevant" / "z above noise floor" labels, and JSON
	// consumers use it to know the floats below are meaningful (rather than
	// zero-because-unset). Because it disambiguates, the floats are NOT omitempty
	// — a MiniLM floor of 0.0 or an exact-boundary z of 0.0 must still serialize
	// rather than silently vanish.
	NoiseFloorApplied bool    `json:"noise_floor_applied,omitempty"`
	TopHitCosine      float64 `json:"top_hit_cosine,omitempty"`
	NoiseFloor        float64 `json:"noise_floor"`
	NoiseFloorSigma   float64 `json:"noise_floor_sigma"`
	RelevanceR        float64 `json:"relevance_r"`
	RelevanceZ        float64 `json:"relevance_z"`
	// LowContrastVault is true when the vault is tight (high note-to-note μ), so
	// a "weak" top hit often means the best available correct match, not
	// "irrelevant". The formatter renders a one-line hint when it's set.
	LowContrastVault bool `json:"low_contrast_vault,omitempty"`
	// TopHitUnembedded is true when a noise floor was requested and similarities
	// were computed, but the top hit has no stored embedding, so its cosine
	// cannot be read. The RRF-gap label is then capped at weak: that gap
	// measures separation from the next hit, not relevance, and a note added
	// since the last index --embed would otherwise read as strong.
	TopHitUnembedded bool `json:"top_hit_unembedded,omitempty"`
	// VaultNoteCount is how many notes the vault holds, used to decide whether a
	// relevance judgement is meaningful at all. Below noisefloor.MinCalibNotes
	// the floor is a shipped default calibrated for a large corpus, so a "weak"
	// or "nothing relevant" verdict states a measurement the vault is too small
	// to support. Zero means "not measured" and preserves the original
	// behaviour for any caller that doesn't populate it.
	VaultNoteCount int `json:"vault_note_count,omitempty"`
	// floorUnmeasured is set when the embedder's shipped noise floor is a
	// placeholder rather than a measurement (noisefloor.HasMeasuredDefault).
	// Below the calibration gate the floor IS that default, so no tier derived
	// from it — confident ones included — is a finding about this vault.
	floorUnmeasured bool
	// Federated, when non-empty, is the cross-vault merged ranking. TopHits
	// stays the OWNING vault's own list: the two answer different questions
	// ("what did this vault rank?" vs "what did the federation rank?") and
	// collapsing them would hide which vault's floor produced the verdict.
	Federated []FederatedHit `json:"federated,omitempty"`
	// Vault names the vault that delivered the body, set only under
	// federation. Without it "here is a note" gives no way to answer "from
	// where?", which is the first question a three-vault agent asks.
	Vault string `json:"vault,omitempty"`
	// FederatedVaults reports every vault that was SEARCHED and what its own
	// floor said, so a reader can tell an empty vault from an unsearched one.
	FederatedVaults []FederatedVaultStatus `json:"federated_vaults,omitempty"`
	// CalibratedPeer is true when a vault other than the owner has at least
	// noisefloor.MinCalibNotes notes and a noise-floor verdict. Set with
	// Federated, before AskFromRank, from HasCalibratedPeer — the one place
	// that rule is computed. BodyDecision drops the small-vault exemption
	// only then. Two fresh vaults have no such peer, and the exemption stays.
	// Not part of the JSON contract.
	CalibratedPeer bool `json:"-"`
	// QueryCapped is set only when a bound shortened ranking.
	// Query itself stays the caller's original text.
	QueryCapped *QueryCapped `json:"query_capped,omitempty"`
	// SparseFormatStale is true when stored sparse vectors predate the format
	// that drops CLS, SEP, PAD, and UNK. Absent when current. schema_version stays v1.
	SparseFormatStale bool `json:"sparse_format_stale,omitempty"`
	// EmbedTextStale is true when stored vectors predate the current embed format.
	// Absent when current. schema_version stays v1.
	EmbedTextStale bool `json:"embed_text_stale,omitempty"`
	// StaleNotes counts delivered notes whose file changed on disk since they
	// were indexed (see MarkChangedOnDisk). Absent when none did.
	StaleNotes int `json:"stale_notes,omitempty"`
	// rankingQuery is the text the forward pass embedded. The cosine uses it,
	// so it stays the same string the dense lane embedded and the memo hits.
	rankingQuery string
}

// tooSmallToJudge reports whether the vault holds too few notes for the
// noise-floor relevance verdict to carry information. It reuses the same gate
// that decides whether a MEASURED calibration snapshot can be trusted — one
// threshold for "enough notes to say something about relevance", so the two
// cannot drift apart.
func (r *AskResult) tooSmallToJudge() bool {
	return r.NoiseFloorApplied && r.VaultNoteCount > 0 && r.VaultNoteCount < noisefloor.MinCalibNotes
}

// HasCalibratedPeer reports whether a vault other than owner can judge the
// query. That takes both halves of the same gate tooSmallToJudge uses: at
// least noisefloor.MinCalibNotes notes, and a noise-floor verdict. An empty
// verdict is unmeasured (no embedder), not a judgement. The owner's own size
// is not a peer.
func HasCalibratedPeer(owner string, noteCounts map[string]int, verdicts map[string]string) bool {
	for name, n := range noteCounts {
		if name == owner {
			continue
		}
		if n >= noisefloor.MinCalibNotes && verdicts[name] != "" {
			return true
		}
	}
	return false
}

// withholdsRelevanceJudgement is the header's rule for not quoting a band.
// A small vault with an unmeasured floor, or a weak / no_match label, is not
// a finding about this vault. A measured strong on a small vault still is.
func (r *AskResult) withholdsRelevanceJudgement() bool {
	if r == nil {
		return false
	}
	return r.tooSmallToJudge() && (r.floorUnmeasured ||
		r.TopHitConfidence == ConfidenceWeak || r.TopHitConfidence == ConfidenceNoMatch)
}

// RelevanceBand is the band ask would show for the top hit. Empty when the
// judgement is withheld, so a caller cannot treat an unmeasured "strong" as close.
func RelevanceBand(r *AskResult) string {
	if r == nil || r.withholdsRelevanceJudgement() {
		return ""
	}
	return r.TopHitConfidence
}

// BandFor is the relevance band ask would show for one hit of a Rank result.
// Empty when the judgement is withheld, or when this hit has no band of its
// own: a noise-floor label needs that hit's cosine, and the keyword fallback
// labels only the top hit. floor is the embedder's shipped noise floor, the
// same ceiling Rank used for the top hit, so that hit matches RelevanceBand
// whenever a judgement is shown.
func BandFor(r *AskResult, id string, floor float64) string {
	if r == nil || id == "" || r.withholdsRelevanceJudgement() {
		return ""
	}
	if r.NoiseFloorApplied {
		cos, ok := r.Similarities[id]
		if !ok {
			return ""
		}
		_, label := noisefloor.Relevance(cos, r.NoiseFloor, r.NoiseFloorSigma, floor)
		return label
	}
	if len(r.TopHits) > 0 && r.TopHits[0].ID == id {
		return r.TopHitConfidence
	}
	return ""
}

// Confidence tier strings. The noisefloor package is the single source of
// truth (Principle 7); these are aliases so the rest of the query package can
// keep referring to query.ConfidenceX without a second literal set that could
// silently drift from the labels Ask now writes via noisefloor.Relevance.
const (
	ConfidenceStrong   = noisefloor.ConfidenceStrong
	ConfidenceModerate = noisefloor.ConfidenceModerate
	ConfidenceWeak     = noisefloor.ConfidenceWeak
	// ConfidenceNoMatch — in noise-floor mode, the top hit is at/below the
	// embedder's noise floor (nothing relevant). In the RRF-gap fallback it
	// means the top results are essentially tied (no clear winner). Both read
	// as "don't commit to top-1".
	ConfidenceNoMatch = noisefloor.ConfidenceNoMatch
)

// Empirical thresholds on the relative gap between top-1 and top-2 scores.
// Re-probed 2026-04-30 against the post-sleep-wave research vault (391+
// notes) after a different agent's evaluation surfaced two failure modes
// in the original 5%/2% calibration:
//
//  1. "Spreading activation" — a clearly canonical query — landed at 1.97%
//     gap and was binned "weak", same label as nonsense. False negative.
//  2. Nonsense queries ("the cake is a lie", "what's the weather") landed
//     at 0–0.7% gap, also "weak". No way to distinguish "borderline real"
//     from "no real signal at all."
//
// Re-probed gap distribution across 19 queries (real, paraphrase, gibberish):
//
//	canonical match  Hebbian learning             5.66%
//	good matches     memory consolidation, REM    3.0–4.1%
//	mid matches      spreading-activation, ACT-R  1.6–2.8%
//	close-but-real   synaptic plasticity, weather 0.5–1.5%
//	tied / nonsense  cake-is-a-lie, plasticity    0–0.5%
//
// New thresholds put each of these in a label that means something:
// - 5%   strong: top-1 clearly ahead — commit to it
// - 1.5% moderate: top-1 ahead but candidates exist — top-2/3 are real options
// - 0.5% weak: top-1 barely ahead — treat top-N as candidates
// - <0.5% no_match: top results essentially tied — no clear winner.
const (
	confidenceStrongThreshold   = 0.05  // gap >= 5%   → strong
	confidenceModerateThreshold = 0.015 // gap >= 1.5% → moderate
	confidenceWeakThreshold     = 0.005 // gap >= 0.5% → weak; below → no_match
)

// computeTopHitConfidence classifies the top hit's confidence based on the
// relative score gap to the next-ranked hit. Returns "" when fewer than 2
// hits exist (no comparison possible) or when top-1's score is non-positive
// (ill-defined denominator).
func computeTopHitConfidenceRRFGap(hits []retrieval.ScoredResult) string {
	if len(hits) < 2 {
		return ""
	}
	top := hits[0].Score
	if top <= 0 {
		return ""
	}
	gap := (top - hits[1].Score) / top
	switch {
	case gap >= confidenceStrongThreshold:
		return ConfidenceStrong
	case gap >= confidenceModerateThreshold:
		return ConfidenceModerate
	case gap >= confidenceWeakThreshold:
		return ConfidenceWeak
	default:
		return ConfidenceNoMatch
	}
}

// AskHits is the search-only equivalent of Ask — runs the retriever
// and computes top-hit confidence, but skips context-pack assembly,
// activation re-scoring, and the RecordNoteAccess fan-out that Ask
// fires on (target + N neighbors).
//
// KNOWN DIVERGENCE (follow-up): AskHits does not compute cosine similarities,
// so it cannot derive noise-floor confidence — it uses the RRF-gap fallback
// label. The same query therefore reads as "relevance: <tier> (R=…)" under
// `ask` but "top-hit confidence: <tier>" under `ask --read N`, with different
// semantics behind the same tier word. The header phrasing differs so the
// derivation is at least visible. Unifying them means computing the top hit's
// cosine here too (an extra embed+score per --read); deferred until that cost
// is justified. Used by callers that want the menu
// without committing to the top hit, e.g. `vaultmind ask --read 2`
// reads hit #2's body — so packing context around hit #1 would
// mis-attribute access events to a note the agent didn't read. The
// caller is responsible for firing access on whatever it chooses to
// read.
func AskHits(ctx context.Context, retriever retrieval.Retriever, query string, searchLimit, forwardTokens, salientTerms int, analyzer QueryAnalyzer) (*AskResult, error) {
	shaped := ShapeQuery(ctx, query, forwardTokens, salientTerms, analyzer)
	if shaped.Report != nil {
		log.Debug().
			Int("embedded_tokens", shaped.Report.EmbeddedTokens).
			Int("total_tokens", shaped.Report.TotalTokens).
			Int("total_chars", shaped.Report.TotalChars).
			Int("salient_terms", shaped.Report.SalientTerms).
			Msg("ask ranking query shaped")
	}
	ctx = contextWithPlan(ctx, shapedPlan{embed: shaped.EmbedText, fts: shaped.FTSText, keep: shaped.Keep})
	// The argument stays the original. Lanes that honor the plan read it from
	// the context; activation ignores the string, and still receives it whole.
	hits, _, err := retriever.Search(ctx, query, searchLimit, 0, index.SearchFilters{})
	if err != nil {
		return nil, err
	}
	return &AskResult{
		Query:            query,
		rankingQuery:     shaped.EmbedText,
		QueryCapped:      shaped.Report,
		TopHits:          hits,
		TopHitConfidence: computeTopHitConfidenceRRFGap(hits),
	}, nil
}

// relevantLaterHits returns the hits after the first whose own relevance
// clears the weak band (z > noisefloor.WeakMaxZ), so a note that genuinely
// answers the question but ranked second still reaches the reader instead of
// losing its place to the top hit's graph neighbours. It needs the per-hit
// cosines and the floor, so without an applied noise floor it returns nil.
//
// The gate is the same band edge that labels the top hit: on the research
// vault it admitted every relevant later hit in the probe set (z 1.1–1.9) and
// none of the off-topic ones (z ≤ 0.7).
func relevantLaterHits(hits []retrieval.ScoredResult, r *AskResult) []memory.Seed {
	if !r.NoiseFloorApplied {
		return nil
	}
	var seeds []memory.Seed
	for _, h := range hits[1:] {
		cos, ok := r.Similarities[h.ID]
		if !ok {
			continue
		}
		// The embedder-default argument only moves the no_match floor, which
		// sits below N; a hit past WeakMaxZ is above N, so N stands in for it.
		z, label := noisefloor.Relevance(cos, r.NoiseFloor, r.NoiseFloorSigma, r.NoiseFloor)
		if z > noisefloor.WeakMaxZ {
			seeds = append(seeds, memory.Seed{ID: h.ID, Confidence: label})
		}
	}
	return seeds
}

// Rank is the search and the relevance band ask computes for the top hit.
// It does not pack context and it does not record a read. Ask applies the
// same band inside finishAsk, then packs. A caller that only needs the
// closest note calls Rank.
func Rank(ctx context.Context, retriever retrieval.Retriever, db *index.DB, cfg AskConfig) (*AskResult, error) {
	// AskHits is the one search. Dense and sparse embed the forward-bounded
	// text; ColBERT and FTS use the salient terms when weights exist.
	// cfg.Query stays the original for the echo.
	result, err := AskHits(ctx, retriever, cfg.Query, cfg.SearchLimit, cfg.QueryForwardTokens, cfg.QuerySalientTerms, AnalyzerFrom(cfg.Embedder))
	if err != nil || result == nil || len(result.TopHits) == 0 {
		return result, err
	}
	applyTopHitRelevance(ctx, result, db, cfg)
	return result, nil
}

// applyTopHitRelevance fills the noise-floor band when a cosine is available,
// and otherwise leaves the RRF-gap label AskHits already stored.
func applyTopHitRelevance(ctx context.Context, result *AskResult, db *index.DB, cfg AskConfig) {
	hits := result.TopHits
	// Compute raw cosine similarities for spreading activation.
	if cfg.Embedder != nil {
		sims, simErr := NoteSimilarities(ctx, result.rankingQuery, cfg.Embedder, db)
		if simErr != nil {
			log.Debug().Err(simErr).Msg("note similarities unavailable; spreading activation disabled for this query")
		} else {
			result.Similarities = sims
		}
	}

	// Honest confidence: with a noise floor and the top hit's cosine in hand,
	// derive the label as z = (top_cosine − N)/σ (see internal/noisefloor),
	// overriding the RRF-gap fallback set when result was built. The RRF gap
	// measures candidate separation; the noise-floor relevance measures how far
	// the top hit clears the off-topic floor, which is the question the agent is
	// actually asking. A top cosine at/below the floor → no_match, which the
	// recall hook treats as "inject nothing".
	if cfg.HasNoiseFloor && result.Similarities != nil {
		if topCosine, ok := result.Similarities[hits[0].ID]; ok {
			var dims int
			if cfg.Embedder != nil {
				dims = cfg.Embedder.Dims()
			}
			// σ: the caller's measured value when set, else the embedder default.
			// Clamped so a degenerate σ can't divide z to a false "strong".
			sigma := cfg.NoiseFloorSigma
			if sigma <= 0 {
				sigma = noisefloor.DefaultDispersion(dims)
			}
			sigma = noisefloor.ClampSigma(sigma)
			embedderN := noisefloor.DefaultNoiseFloor(dims)
			z, label := noisefloor.Relevance(topCosine, cfg.NoiseFloor, sigma, embedderN)
			result.TopHitCosine = topCosine
			result.NoiseFloor = cfg.NoiseFloor
			result.NoiseFloorSigma = sigma
			result.RelevanceR = topCosine - cfg.NoiseFloor
			result.RelevanceZ = z
			result.TopHitConfidence = label
			result.NoiseFloorApplied = true
			result.LowContrastVault = cfg.VaultLowContrast
			result.floorUnmeasured = !noisefloor.HasMeasuredDefault(dims)
			// Vault size decides whether the verdict just computed means
			// anything (see AskResult.tooSmallToJudge). Best-effort: a count
			// failure leaves 0 = "not measured", which keeps the original
			// labelling rather than silently switching to the small-vault one.
			if n, cntErr := db.NoteCount(); cntErr != nil {
				log.Debug().Err(cntErr).Msg("note count failed; relevance label keeps default calibration posture")
			} else {
				result.VaultNoteCount = n
			}
		} else {
			// The top hit has no stored embedding, so the floor cannot judge
			// it. The RRF gap only measures separation from the next hit; a
			// lone keyword hit separates well and would otherwise read strong.
			// Cap that label at weak. A label that is already weak or no_match
			// stays as it is — never raise one.
			log.Debug().Str("top_hit_id", hits[0].ID).
				Msg("noise floor requested but top hit has no cosine; label capped at weak")
			result.TopHitUnembedded = true
			switch result.TopHitConfidence {
			case ConfidenceStrong, ConfidenceModerate:
				result.TopHitConfidence = ConfidenceWeak
			}
		}
	}
}

// Ask searches the vault for the query, computes raw cosine similarities
// (when an embedder is available), recomputes activation scores with
// spreading activation (via ActivationFunc), then packs token-budgeted
// context around the top hit. Context-pack failure is non-fatal.
func Ask(ctx context.Context, retriever retrieval.Retriever, resolver *graph.Resolver, db *index.DB, cfg AskConfig) (*AskResult, error) {
	// AskHits is the one search. Dense and sparse embed the forward-bounded
	// text; ColBERT and FTS use the salient terms when weights exist.
	// cfg.Query stays the original for the echo.
	result, err := AskHits(ctx, retriever, cfg.Query, cfg.SearchLimit, cfg.QueryForwardTokens, cfg.QuerySalientTerms, AnalyzerFrom(cfg.Embedder))
	if err != nil {
		return nil, err
	}
	return finishAsk(ctx, resolver, db, cfg, result)
}

// errNoPreparedRank refuses to search as a fallback. A nil rank means the
// caller lost the first pass; searching here would put the owner's second
// hybrid search back.
var errNoPreparedRank = errors.New("ask from rank: no prepared result")

// AskFromRank packs context and records access from a search that already
// ran. It does not search. ranked.rankingQuery is the text that search
// embedded, so the delivery cosine hits the same memo entry.
func AskFromRank(ctx context.Context, resolver *graph.Resolver, db *index.DB, cfg AskConfig, ranked *AskResult) (*AskResult, error) {
	if ranked == nil {
		return nil, errNoPreparedRank
	}
	ranked.Query = cfg.Query
	return finishAsk(ctx, resolver, db, cfg, ranked)
}

// finishAsk delivers the answer, then stamps which notes closed a recorded
// gap. The stamp is one lookup for the command, including the early returns
// below. A lookup failure is logged and the answer still returns: the credit
// line is evidence, not a gate on the answer.
func finishAsk(ctx context.Context, resolver *graph.Resolver, db *index.DB, cfg AskConfig, result *AskResult) (*AskResult, error) {
	delivered, err := deliverAsk(ctx, resolver, db, cfg, result)
	if delivered != nil {
		if creditErr := attachGapCredits(db, delivered); creditErr != nil {
			log.Debug().Err(creditErr).Msg("gap credit lookup failed")
		}
	}
	return delivered, err
}

// deliverAsk is the delivery half of Ask: similarities, noise floor, context
// pack, and access rows. The search that produced result has already run.
func deliverAsk(ctx context.Context, resolver *graph.Resolver, db *index.DB, cfg AskConfig, result *AskResult) (*AskResult, error) {
	hits := result.TopHits
	if len(hits) == 0 {
		return result, nil
	}
	applyTopHitRelevance(ctx, result, db, cfg)

	// Recall floor: nothing is relevant (top hit at/below the noise floor) and
	// the caller opted into suppression — stop here. Skipping the context pack
	// and its access fan-out means an ambient recall on an off-domain prompt
	// injects nothing AND doesn't reinforce the irrelevant note it surfaced.
	// Gated on NoiseFloorApplied so this fires only on the honest noise-floor
	// no_match, never the RRF-gap fallback's "results essentially tied" no_match
	// (that means "no clear winner", not "nothing relevant").
	if cfg.SuppressOnNoMatch && result.NoiseFloorApplied && result.TopHitConfidence == noisefloor.ConfidenceNoMatch {
		return result, nil
	}

	// Recompute activation scores with similarity data when available.
	activationScores := cfg.ActivationScores
	if result.Similarities != nil && cfg.ActivationFunc != nil {
		if updated := cfg.ActivationFunc(result.Similarities); updated != nil {
			activationScores = updated
		}
	}

	packResult, packErr := memory.ContextPack(resolver, db, memory.ContextPackConfig{
		Input:            hits[0].ID,
		Budget:           cfg.Budget,
		Depth:            1,
		MaxItems:         cfg.MaxItems,
		Slim:             true,
		ActivationScores: activationScores,
		ExcerptTokens:    cfg.ExcerptTokens,
		OverflowExcerpt:  overflowPassage(ctx, db, cfg, result.rankingQuery),
		Seeds:            relevantLaterHits(hits, result),
		IncludeDrafts:    cfg.IncludeDrafts,
	})
	if packErr != nil {
		log.Debug().Err(packErr).Str("note_id", hits[0].ID).Msg("context-pack failed; returning search results only")
		return result, nil
	}

	if excerptErr := applyPassageExcerpt(ctx, db, cfg, result.rankingQuery, packResult); excerptErr != nil {
		log.Debug().Err(excerptErr).Str("note_id", hits[0].ID).Msg("passage selection unavailable; keeping original excerpt")
	}

	markShownBefore(packResult, cfg.ShownBefore)
	result.Context = packResult

	// Plasticity roadmap step 5 reinforcement signal — record every note
	// that genuinely entered the agent's working context as a result of
	// this Ask. Track A.2 of the 2026-04-29 zoom-out widened this from
	// just the context-pack target to also cover every neighbor included
	// in the pack. Rationale: the neighbor frontmatter (and possibly
	// body) is now in the agent's context window — that's a real
	// retrieval-access event by ACT-R lights, not just framing for the
	// target. Uniform +1 per accessed note; weighting can come later
	// once the ranking layer actually consumes the counts (slice 5b').
	// Best-effort: each per-note tracking miss is logged at debug and
	// never fails the user query.
	// One question, asked once, for both ledgers and every row below.
	askDelivered, _ := result.DeliveredTo(cfg.PointersOnly, cfg.JSONOutput)

	if packResult != nil {
		if packResult.TargetID != "" {
			// Target of an Ask is high-intent — agent named the topic
			// and got back its body. CallerAgent.
			// Delivery comes from DeliveredTo — the same value the experiment
			// ledger records — so the two ledgers cannot disagree about the same
			// event. Qualified per note by whether THAT note carried text: a
			// delivering ask still delivers nothing for an item with no body.
			targetDelivered := askDelivered && packResult.Target != nil && packResult.Target.Body != ""
			if recErr := index.RecordNoteAccessDelivered(db, packResult.TargetID, index.CallerAgent, targetDelivered); recErr != nil {
				log.Debug().Err(recErr).Str("note_id", packResult.TargetID).Msg("recording note access failed (non-fatal)")
			}
		}
		for _, item := range packResult.Context {
			if item.ID == "" {
				continue
			}
			// Context-pack neighbors are medium-intent — they entered
			// the agent's working context as a result of the target
			// query, not by direct naming. CallerAgentNeighbor lets
			// `self` (or future ranking) treat them differently from
			// direct reads if it wants to.
			if recErr := index.RecordNoteAccessDelivered(db, item.ID, index.CallerAgentNeighbor, askDelivered && item.Body != ""); recErr != nil {
				log.Debug().Err(recErr).Str("note_id", item.ID).Msg("recording context-pack neighbor access failed (non-fatal)")
			}
		}
	}

	return result, nil
}

// markShownBefore withholds the text of notes in shown, keeping their titles,
// and takes that text out of the token count so the header reports what was
// actually sent.
func markShownBefore(pack *memory.ContextPackResult, shown map[string]bool) {
	if len(shown) == 0 || pack == nil {
		return
	}
	if t := pack.Target; t != nil && shown[pack.TargetID] {
		pack.UsedTokens -= memory.EstimateTokens(t.Body)
		t.Body, t.BodyExcerpted, t.ShownBefore = "", false, true
		t.PassageSelector = "none"
	}
	for i := range pack.Context {
		item := &pack.Context[i]
		if !shown[item.ID] {
			continue
		}
		pack.UsedTokens -= memory.EstimateTokens(item.Body)
		item.Body, item.BodyIncluded, item.BodyExcerpted, item.ShownBefore = "", false, false, true
		item.PassageSelector = ""
	}
}

// DeliveredIDs is the notes whose text this answer carries — what a session
// ledger records as shown.
func (r *AskResult) DeliveredIDs() []string {
	if r == nil || r.Context == nil {
		return nil
	}
	var ids []string
	if t := r.Context.Target; t != nil && t.Body != "" {
		ids = append(ids, r.Context.TargetID)
	}
	for _, item := range r.Context.Context {
		if item.Body != "" {
			ids = append(ids, item.ID)
		}
	}
	return ids
}
