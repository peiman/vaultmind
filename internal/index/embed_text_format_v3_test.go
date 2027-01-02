package index

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/peiman/vaultmind/internal/embedding"
	"github.com/stretchr/testify/require"
)

func TestEmbedTextStale_StampTwoDependsOnModel(t *testing.T) {
	for _, tc := range []struct {
		name, vector string
		format       int
		stale        bool
	}{
		{name: "old minilm", vector: "embedding = x'" + strings.Repeat("00", 384*4) + "'", format: 1, stale: true},
		{name: "minilm stamp two", vector: "embedding = x'" + strings.Repeat("00", 384*4) + "'", format: 2, stale: false},
		{name: "bgem3 dense", vector: "embedding = x'" + strings.Repeat("00", 1024*4) + "', sparse_embedding = x'00', colbert_embedding = x'00'", format: 2, stale: true},
		{name: "bgem3 sparse", vector: "sparse_embedding = x'00'", format: 2, stale: true},
		{name: "current bgem3", vector: "embedding = x'" + strings.Repeat("00", 1024*4) + "', sparse_embedding = x'00', colbert_embedding = x'00'", format: 3, stale: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := Open(filepath.Join(t.TempDir(), "index.db"))
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			_, err = db.Exec("INSERT INTO notes (id, path, hash, mtime) VALUES ('n', 'n.md', 'h', 1)")
			require.NoError(t, err)
			_, err = db.Exec("UPDATE notes SET " + tc.vector + " WHERE id = 'n'")
			require.NoError(t, err)
			require.NoError(t, WriteEmbedTextFormat(db, tc.format))
			stale, err := EmbedTextStale(db)
			require.NoError(t, err)
			require.Equal(t, tc.stale, stale)
		})
	}
}

func TestEmbedResolved_StampTwoBGEM3RewritesAllVectorsAndPassages(t *testing.T) {
	dbPath := seedStampTwoPassageDB(t)
	oldDense := EncodeEmbedding([]float32{9, 9, 9, 9})
	oldSparse := EncodeSparseEmbedding(map[int32]float32{0: 1})
	oldColBERT := EncodeColBERTEmbedding([][]float32{{8, 8}})
	idx := NewIndexer(t.TempDir(), dbPath, nil)
	idx.UpgradeEmbedText = true
	res, err := idx.embedResolved(context.Background(), dbPath, &textRecordingFull{}, embedding.ModelBGEM3, false)
	require.NoError(t, err)
	require.Equal(t, 2, res.Embedded)
	require.Equal(t, 2, res.PassageEmbedded)

	db, err := Open(dbPath)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	for _, id := range []string{"a", "b"} {
		dense, sparse, colbert := blobsOf(t, db, id)
		require.NotEqual(t, oldDense, dense)
		require.NotEqual(t, oldSparse, sparse)
		require.NotEqual(t, oldColBERT, colbert)
		passages, err := LoadPassageVectors(db, id)
		require.NoError(t, err)
		require.Len(t, passages, 1)
		require.NotEqual(t, []float32{8, 8}, passages[0].Dense)
	}
	format, err := ReadEmbedTextFormat(db)
	require.NoError(t, err)
	require.Equal(t, 3, format)
}

func seedStampTwoPassageDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "index.db")
	db, err := Open(dbPath)
	require.NoError(t, err)
	for _, id := range []string{"a", "b"} {
		insertEmbeddedNote(t, db, id, "Title "+id, strings.Repeat("prose ", 120))
		_, err = db.Exec("INSERT INTO passage_vectors VALUES (?, 0, 0, 6, ?)", id, EncodeEmbedding([]float32{8, 8}))
		require.NoError(t, err)
	}
	require.NoError(t, WriteEmbedTextFormat(db, 2))
	require.NoError(t, db.Close())
	return dbPath
}

func TestEmbedResolved_InterruptedStampTwoUpgradeStaysStale(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "index.db")
	db, err := Open(dbPath)
	require.NoError(t, err)
	insertEmbeddedNote(t, db, "a", "Alpha", "alpha body")
	require.NoError(t, WriteEmbedTextFormat(db, 2))
	require.NoError(t, db.Close())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	idx := NewIndexer(t.TempDir(), dbPath, nil)
	idx.UpgradeEmbedText = true
	_, err = idx.embedResolved(ctx, dbPath, &textRecordingFull{}, embedding.ModelBGEM3, false)
	require.NoError(t, err)
	stale, err := EmbedTextStaleFile(dbPath)
	require.NoError(t, err)
	require.True(t, stale)
}

// Purging the notes takes their passages along (migration 011), so a --full
// upgrade that dies right after the purge leaves no old passage behind.
func TestPurgeEmbeddings_AlsoRemovesPassageVectors(t *testing.T) {
	dbPath := seedStampTwoPassageDB(t)
	_, err := PurgeEmbeddings(dbPath)
	require.NoError(t, err)
	db, err := Open(dbPath)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	var n int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM passage_vectors").Scan(&n))
	require.Zero(t, n)
}
