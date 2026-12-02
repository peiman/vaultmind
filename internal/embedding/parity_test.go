//go:build parity

package embedding

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	parityOutputEnv   = "VAULTMIND_PARITY_OUT"
	parityBaselineEnv = "VAULTMIND_PARITY_BASELINE"
	parityLimitEnv    = "VAULTMIND_PARITY_N"
)

type parityFixture struct {
	Path string
	Text string
}

func TestBGEM3DependencyParity(t *testing.T) {
	outputPath, baselinePath := os.Getenv(parityOutputEnv), os.Getenv(parityBaselineEnv)
	if outputPath == "" && baselinePath == "" {
		t.Skipf("set %s or %s to run", parityOutputEnv, parityBaselineEnv)
	}
	cacheDir := parityCacheDir(t)
	if !parityModelPresent(cacheDir) {
		t.Skipf("BGE-M3 model is absent from %s", cacheDir)
	}
	fixtures, err := loadParityFixtures()
	require.NoError(t, err)
	fixtures = limitParityFixtures(t, fixtures)
	snapshot, err := collectParitySnapshot(t.Context(), cacheDir, fixtures)
	require.NoError(t, err)
	if outputPath != "" {
		require.NoError(t, writeParitySnapshot(outputPath, snapshot))
		t.Logf("wrote %d %s embeddings to %s", len(snapshot.Notes), snapshot.Backend, outputPath)
	}
	if baselinePath != "" {
		compareParitySnapshot(t, baselinePath, snapshot)
	}
}

func parityCacheDir(t *testing.T) string {
	t.Helper()
	if configured := os.Getenv("VAULTMIND_PARITY_MODEL_CACHE"); configured != "" {
		return configured
	}
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	return filepath.Join(home, ".vaultmind", "models")
}

func parityModelPresent(cacheDir string) bool {
	modelDir := hugotModelDir(cacheDir, BGEM3ModelName)
	for _, file := range bgem3Files {
		info, err := os.Stat(filepath.Join(modelDir, file.local))
		if err != nil || info.Size() != file.size {
			return false
		}
	}
	return true
}

func loadParityFixtures() ([]parityFixture, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("locating parity test source")
	}
	root := filepath.Join(filepath.Dir(source), "..", "..", "test", "fixtures", "testvault")
	paths, err := filepath.Glob(filepath.Join(root, "*", "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	fixtures := make([]parityFixture, 0, len(paths))
	for _, path := range paths {
		raw, readErr := os.ReadFile(path) //nolint:gosec // fixed repository fixture tree
		if readErr != nil {
			return nil, readErr
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil, relErr
		}
		fixtures = append(fixtures, parityFixture{Path: filepath.ToSlash(relative), Text: string(raw)})
	}
	return fixtures, nil
}

func limitParityFixtures(t *testing.T, fixtures []parityFixture) []parityFixture {
	t.Helper()
	raw := os.Getenv(parityLimitEnv)
	if raw == "" {
		return fixtures
	}
	limit, err := strconv.Atoi(raw)
	require.NoError(t, err, "%s must be an integer", parityLimitEnv)
	require.Positive(t, limit, "%s must be positive", parityLimitEnv)
	if limit < len(fixtures) {
		return fixtures[:limit]
	}
	return fixtures
}

func collectParitySnapshot(ctx context.Context, cacheDir string, fixtures []parityFixture) (paritySnapshot, error) {
	cfg := HugotConfig{
		ModelName: BGEM3ModelName, CacheDir: cacheDir, Dims: BGEM3Dims,
		MaxTokens: BGEM3EmbedMaxTokens, OnnxFilePath: BGEM3OnnxFilePath,
	}
	embedder, err := NewBGEM3Embedder(ctx, cfg)
	if err != nil {
		return paritySnapshot{}, err
	}
	defer func() { _ = embedder.Close() }()
	snapshot := paritySnapshot{Backend: BackendName(), Notes: make([]parityNote, 0, len(fixtures))}
	for _, fixture := range fixtures {
		note, embedErr := collectParityNote(ctx, embedder, fixture)
		if embedErr != nil {
			return paritySnapshot{}, fmt.Errorf("%s: %w", fixture.Path, embedErr)
		}
		snapshot.Notes = append(snapshot.Notes, note)
	}
	return snapshot, nil
}

func collectParityNote(ctx context.Context, embedder *BGEM3Embedder, fixture parityFixture) (parityNote, error) {
	dense, err := embedder.Embed(ctx, fixture.Text)
	if err != nil {
		return parityNote{}, err
	}
	full, err := embedder.EmbedFull(ctx, fixture.Text)
	if err != nil {
		return parityNote{}, err
	}
	if !slices.Equal(dense, full.Dense) {
		return parityNote{}, fmt.Errorf("Embed dense output differs from EmbedFull dense output")
	}
	return parityNote{
		Path: fixture.Path, Dense: full.Dense, Sparse: full.Sparse, ColBERT: full.ColBERT,
	}, nil
}

func writeParitySnapshot(path string, snapshot paritySnapshot) error {
	encoded, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	return os.WriteFile(path, encoded, 0o600)
}

func readParitySnapshot(path string) (paritySnapshot, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // explicit operator-provided baseline path
	if err != nil {
		return paritySnapshot{}, err
	}
	var snapshot paritySnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return paritySnapshot{}, err
	}
	return snapshot, nil
}

func compareParitySnapshot(t *testing.T, path string, candidate paritySnapshot) {
	t.Helper()
	baseline, err := readParitySnapshot(path)
	require.NoError(t, err)
	report, err := compareParity(baseline, candidate)
	require.NoError(t, err)
	t.Log("\n" + formatParityReport(report))
	for _, violation := range parityViolations(report) {
		t.Errorf("parity tolerance exceeded: %s", violation)
	}
}
