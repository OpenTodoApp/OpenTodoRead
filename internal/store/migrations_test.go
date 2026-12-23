package store

import (
	"encoding/json"
	"os"
	"testing"
)

// Servers that follow main have run its migrations, and count them by position: one put before them, or changed, never
// runs there. scripts/check-migrations.sh runs this twice: on main, to write its migrations, and here, to compare.
func TestMigrationsAreOnlyAddedAtTheEnd(t *testing.T) {
	path := os.Getenv("OTR_MAIN_MIGRATIONS")
	if path == "" {
		t.Skip("scripts/check-migrations.sh runs it")
	}
	if os.Getenv("OTR_WRITE_MIGRATIONS") != "" {
		b, err := json.Marshal(migrations)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var onMain []string
	if err := json.Unmarshal(b, &onMain); err != nil {
		t.Fatal(err)
	}
	if len(onMain) == 0 || len(migrations) < len(onMain) {
		t.Fatalf("main has %d migrations, this branch %d", len(onMain), len(migrations))
	}
	for i, sql := range onMain {
		if migrations[i] != sql {
			t.Fatalf("migration %d is not main's. Put a new one after main's %d, and leave those as they are.\nmain:\n%s\nhere:\n%s",
				i+1, len(onMain), sql, migrations[i])
		}
	}
}
