package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestProjectsNewestFirst(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	prev := DB
	DB = db
	t.Cleanup(func() {
		db.Close()
		DB = prev
	})

	_, err = db.Exec(`
		CREATE TABLE projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			tech_stack TEXT NOT NULL,
			deployed TEXT NOT NULL,
			description TEXT,
			github_url TEXT,
			url TEXT,
			year INTEGER
		);
		INSERT INTO projects (name, tech_stack, deployed, description, github_url, url, year) VALUES
			('A', 'match', '-', '', '', '', 2024),
			('B match', 'Go', '-', '', '', '', 2026),
			('C', 'Go', '-', 'other', '', '', 2025),
			('D', 'Go', '-', 'match', '', '', 2026);`)
	if err != nil {
		t.Fatal(err)
	}

	check := func(label string, got []Project, err error, wantNames, wantYears []string) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if len(got) != len(wantNames) {
			t.Fatalf("%s: got %d projects, want %d", label, len(got), len(wantNames))
		}
		for i, p := range got {
			if p.Name != wantNames[i] || p.Year != wantYears[i] {
				t.Errorf("%s[%d] = %q (%s), want %q (%s)", label, i, p.Name, p.Year, wantNames[i], wantYears[i])
			}
		}
	}

	all, err := GetAllProjects()
	check("all", all, err, []string{"D", "B match", "C", "A"}, []string{"2026", "2026", "2025", "2024"})

	found, err := SearchProjects("match")
	check("search", found, err, []string{"D", "B match", "A"}, []string{"2026", "2026", "2024"})
}
