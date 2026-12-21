package database_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"exam-backend/internal/database"
)

// Covers AUD-002: databases built by initdb, or wrongly marked as migrated.
func TestLegacyRepair(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	files, _ := filepath.Glob("../../sql/migrations/*.sql")

	for name, recordAll := range map[string]bool{"initdb without history": false, "history lies": true} {
		if _, err := db.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
			t.Fatal(err)
		}
		db.Reset()
		for _, f := range files {
			if filepath.Base(f) >= "014" {
				break
			}
			sql, _ := os.ReadFile(f)
			if _, err := db.Exec(ctx, string(sql)); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
		}
		if recordAll {
			db.Exec(ctx, "CREATE TABLE schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())")
			for _, f := range files {
				if filepath.Base(f) < "017" {
					db.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", filepath.Base(f))
				}
			}
		}
		db.Reset()
		if err := database.RunMigrations(ctx, db, "../../sql/migrations"); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := db.Exec(ctx, "SELECT max_grade FROM exams"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := db.Exec(ctx, "INSERT INTO question_bank (type, content) VALUES ('short_answer', 'x')"); err != nil {
			t.Logf("%s: short_answer insert: %v", name, err)
			var ok bool
			db.QueryRow(ctx, "SELECT pg_get_constraintdef(oid) LIKE '%short_answer%' FROM pg_constraint WHERE conname = 'question_bank_type_check'").Scan(&ok)
			if !ok {
				t.Errorf("%s: short_answer still rejected", name)
			}
		}
	}
}
