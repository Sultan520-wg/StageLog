package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		datum TEXT NOT NULL,
		weeknummer INTEGER NOT NULL,
		minuten INTEGER NOT NULL,
		beschrijving TEXT NOT NULL,
		leerdoel TEXT NOT NULL DEFAULT ''
	)`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("database sluiten: %v", err)
		}
	})
	return db
}

func TestVerwijderLogregelsSelecteertEenVanMeerdere(t *testing.T) {
	db := newTestDB(t)
	for _, description := range []string{"eerste activiteit", "tweede activiteit"} {
		if err := AddLog(db, "2026-10-09", 41, 45, description, ""); err != nil {
			t.Fatal(err)
		}
	}
	logs, err := GetLogsByWeekAndMinutes(db, 41, 45)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("verwacht 2 overeenkomsten, kreeg %d", len(logs))
	}

	var output bytes.Buffer
	input := bufio.NewReader(strings.NewReader("2\nja\n"))
	if err := verwijderLogregels(db, []string{"41", "45"}, input, &output); err != nil {
		t.Fatal(err)
	}

	remaining, err := GetLogsByWeek(db, 41)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].ID != logs[0].ID {
		t.Fatalf("onverwachte resterende logregels: %+v", remaining)
	}
	if !strings.Contains(output.String(), "Logregel 2 verwijderd.") {
		t.Fatalf("bevestiging van verwijdering ontbreekt: %s", output.String())
	}
}

func TestVerwijderLogregelsAnnulerenBehoudtLogregel(t *testing.T) {
	db := newTestDB(t)
	if err := AddLog(db, "2026-10-09", 41, 45, "activiteit", ""); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	input := bufio.NewReader(strings.NewReader("nee\n"))
	if err := verwijderLogregels(db, []string{"41", "45"}, input, &output); err != nil {
		t.Fatal(err)
	}

	logs, err := GetLogsByWeek(db, 41)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("annuleren verwijderde de logregel: %+v", logs)
	}
	if !strings.Contains(output.String(), "Verwijderen geannuleerd.") {
		t.Fatalf("annuleringsmelding ontbreekt: %s", output.String())
	}
}
