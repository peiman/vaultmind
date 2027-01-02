package index

import (
	"fmt"

	"github.com/peiman/vaultmind/internal/embedding"
)

// EmbeddedModel names the model the vault's embeddings were made with: BGE-M3
// when any note has a 1024-d dense, sparse, or ColBERT vector, MiniLM when only dense vectors
// exist, and "" for a vault that was never embedded. A write embeds its note
// with this model, so one index never mixes models.
//
//nolint:contextcheck // Open does not accept a context; these are two fast count queries
func EmbeddedModel(dbPath string) (string, error) {
	db, err := Open(dbPath)
	if err != nil {
		return "", fmt.Errorf("opening index database: %w", err)
	}
	defer func() { _ = db.Close() }()

	bge, err := hasBGEM3Vectors(db)
	if err != nil {
		return "", err
	}
	var dense int
	if err := db.QueryRow("SELECT COUNT(embedding) FROM notes").Scan(&dense); err != nil {
		return "", fmt.Errorf("counting embeddings: %w", err)
	}
	switch {
	case bge:
		return embedding.ModelBGEM3, nil
	case dense > 0:
		return embedding.ModelMiniLM, nil
	}
	return "", nil
}

// PendingEmbeddings counts the notes that have no vectors for model yet — what
// an incremental embed pass would embed.
func PendingEmbeddings(dbPath, model string) (int, error) {
	pending, _, err := countPendingForModel(dbPath, model)
	return pending, err
}
