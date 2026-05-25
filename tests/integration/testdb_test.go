package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	sqlitepersistence "orcamento/internal/persistence/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	root := filepath.Join("..", "..")
	db, err := sqlitepersistence.Open(
		context.Background(),
		filepath.Join(t.TempDir(), "test.db"),
		filepath.Join(root, "migrations"),
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Fatalf("close test database: %v", err)
		}
	})
	return db
}
