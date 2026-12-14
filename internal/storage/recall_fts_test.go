package storage

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func seedPref(t *testing.T, id, category, statement string, conf, imp float64) {
	t.Helper()
	db := DB()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`INSERT INTO preferences(id, category, statement, confidence, importance, source, provenance, valid_from, created_at, last_reinforced_at, reinforcement_count, trust_tier, veracity)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, category, statement, conf, imp, "explicit_prefer", `["explicit_prefer"]`, now, now, now, 1, "STATED", "stated")
	if err != nil {
		t.Fatalf("seedPref %s: %v", id, err)
	}
}

func TestRecallPreferencesMultiWordAndCategoryFTS(t *testing.T) {
	db := openMem(t)
	seedPref(t, "p-vi-dec", "Formatting", "Prefers Vietnamese prose and slides to use comma decimals without trailing zeros — 1,7%, 9,4 triệu.", 0.82, 0.8)
	seedPref(t, "p-vgp-voice", "Workflow", "For all VGP drafting, prefers writing strictly in Thinh's voice from verified work.", 0.80, 0.8)
	seedPref(t, "p-ui-trunc", "Design", "Never let UI pills or headers get truncated with ellipsis.", 0.90, 0.9)
	seedPref(t, "p-au-co", "Communication", "For 179-AU_CO debriefs, use Northern Vietnamese caveman voice.", 0.78, 0.7)

	cases := []struct {
		query  string
		wantID string
	}{
		{"Vietnamese decimals", "p-vi-dec"},
		{"VGP voice", "p-vgp-voice"},
		{"Formatting decimals", "p-vi-dec"},
		{"UI truncation", "p-ui-trunc"},
		{"179-AU_CO", "p-au-co"},
		{"9,4 triệu", "p-vi-dec"},
	}
	for _, tc := range cases {
		res, err := Recall(db, tc.query, 10, false)
		if err != nil {
			t.Fatalf("Recall(%q) error: %v", tc.query, err)
		}
		found := false
		for _, r := range res {
			if r.ID == tc.wantID && r.Table == "preferences" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Recall(%q): wanted preference %s, got %+v", tc.query, tc.wantID, res)
		}
	}
}

func TestRecallWorkingMemoryPunctuationSafe(t *testing.T) {
	db := openMem(t)
	id1, err := Remember(db, "owner-lens Gate 0 checks bot:VGP deliverables cleanly.", "s1", 0.8, "working_memory")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"owner-lens", "bot:VGP", "owner-lens bot:VGP", `quote"test (paren)`} {
		res, err := Recall(db, q, 10, false)
		if err != nil {
			t.Fatalf("Recall(%q) error: %v", q, err)
		}
		if !strings.Contains(q, "quote") {
			found := false
			for _, r := range res {
				if r.ID == id1 {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Recall(%q): wanted working_memory %s, got %+v", q, id1, res)
			}
		}
	}
}

func TestOpenAppliesWALAutoCheckpointAndFlush(t *testing.T) {
	Close()
	db, err := Open(filepath.Join(t.TempDir(), "wal-check.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(Close)
	var pages int
	if err := db.QueryRow(`PRAGMA wal_autocheckpoint`).Scan(&pages); err != nil {
		t.Fatalf("wal_autocheckpoint query: %v", err)
	}
	if pages <= 0 || pages > 256 {
		t.Fatalf("wal_autocheckpoint = %d, want 1..256", pages)
	}
	if err := CheckpointWAL(db); err != nil {
		t.Fatalf("CheckpointWAL: %v", err)
	}
}
