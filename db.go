package main

import (
	"database/sql"

	_ "modernc.org/sqlite" // SQLite-driver zonder aparte C-compiler.
)

// LogRegel bevat een activiteit uit het stageboek.
type LogRegel struct {
	ID           int
	Datum        string
	Weeknummer   int
	Minuten      int
	Beschrijving string
	Leerdoel     string
}

// Reflectie bevat de twee vragen en antwoorden van een week.
type Reflectie struct {
	Weeknummer int
	Vraag1     string
	Antwoord1  string
	Vraag2     string
	Antwoord2  string
}

// InitDB opent het SQLite-bestand en maakt de tabellen aan als dat nodig is.
func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "stagelogboek.db")
	if err != nil {
		return nil, err
	}
	// SQLite verwerkt één schrijfactie tegelijk. Eén verbinding voorkomt
	// lockproblemen bij deze kleine CLI.
	db.SetMaxOpenConns(1)

	queries := []string{
		`CREATE TABLE IF NOT EXISTS logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			datum TEXT NOT NULL,
			weeknummer INTEGER NOT NULL,
			minuten INTEGER NOT NULL CHECK (minuten > 0),
			beschrijving TEXT NOT NULL CHECK (length(trim(beschrijving)) > 0),
			leerdoel TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE TABLE IF NOT EXISTS reflecties (
			weeknummer INTEGER PRIMARY KEY,
			vraag1 TEXT NOT NULL,
			antwoord1 TEXT NOT NULL,
			vraag2 TEXT NOT NULL,
			antwoord2 TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_logs_datum ON logs(datum);`,
		`CREATE INDEX IF NOT EXISTS idx_logs_weeknummer ON logs(weeknummer);`,
	}
	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			db.Close()
			return nil, err
		}
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// AddLog slaat een logregel op. De datum en week zijn vooraf gecontroleerd.
func AddLog(db *sql.DB, datum string, weeknummer, minuten int, beschrijving, leerdoel string) error {
	_, err := db.Exec(
		`INSERT INTO logs (datum, weeknummer, minuten, beschrijving, leerdoel)
		 VALUES (?, ?, ?, ?, ?)`,
		datum, weeknummer, minuten, beschrijving, leerdoel,
	)
	return err
}

// GetLogs haalt alle logregels op, eventueel voor één datum.
func GetLogs(db *sql.DB, filterDatum string) ([]LogRegel, error) {
	if filterDatum != "" {
		return queryLogs(db, `SELECT id, datum, weeknummer, minuten, beschrijving, COALESCE(leerdoel, '')
			FROM logs WHERE datum = ? ORDER BY datum, id`, filterDatum)
	}
	return queryLogs(db, `SELECT id, datum, weeknummer, minuten, beschrijving, COALESCE(leerdoel, '')
		FROM logs ORDER BY datum, id`)
}

// GetLogsByPeriod haalt logregels binnen de opgegeven datums op.
func GetLogsByPeriod(db *sql.DB, vanaf, tot string) ([]LogRegel, error) {
	return queryLogs(db, `SELECT id, datum, weeknummer, minuten, beschrijving, COALESCE(leerdoel, '')
		FROM logs WHERE datum >= ? AND datum <= ? ORDER BY datum, id`, vanaf, tot)
}

// GetLogsByWeek haalt alle logregels van een week op.
func GetLogsByWeek(db *sql.DB, weeknummer int) ([]LogRegel, error) {
	return queryLogs(db, `SELECT id, datum, weeknummer, minuten, beschrijving, COALESCE(leerdoel, '')
		FROM logs WHERE weeknummer = ? ORDER BY datum, id`, weeknummer)
}

// GetLogsByWeekAndMinutes haalt regels op die overeenkomen met week en duur.
func GetLogsByWeekAndMinutes(db *sql.DB, weeknummer, minuten int) ([]LogRegel, error) {
	return queryLogs(db, `SELECT id, datum, weeknummer, minuten, beschrijving, COALESCE(leerdoel, '')
		FROM logs WHERE weeknummer = ? AND minuten = ? ORDER BY datum, id`, weeknummer, minuten)
}

// DeleteLog verwijdert alleen de regel die nog overeenkomt met de opgegeven gegevens.
func DeleteLog(db *sql.DB, log LogRegel) (bool, error) {
	result, err := db.Exec(
		`DELETE FROM logs WHERE id = ? AND weeknummer = ? AND minuten = ?`,
		log.ID, log.Weeknummer, log.Minuten,
	)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rowsAffected == 1, nil
}

func queryLogs(db *sql.DB, query string, args ...any) ([]LogRegel, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]LogRegel, 0)
	for rows.Next() {
		var log LogRegel
		if err := rows.Scan(&log.ID, &log.Datum, &log.Weeknummer, &log.Minuten, &log.Beschrijving, &log.Leerdoel); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

// SaveReflectie bewaart de antwoorden voor een week.
func SaveReflectie(db *sql.DB, week int, vraag1, antwoord1, vraag2, antwoord2 string) error {
	_, err := db.Exec(
		`INSERT OR REPLACE INTO reflecties
		 (weeknummer, vraag1, antwoord1, vraag2, antwoord2) VALUES (?, ?, ?, ?, ?)`,
		week, vraag1, antwoord1, vraag2, antwoord2,
	)
	return err
}

// GetReflectie haalt de reflectie van een week op, als die bestaat.
func GetReflectie(db *sql.DB, weeknummer int) (*Reflectie, error) {
	var reflectie Reflectie
	err := db.QueryRow(
		`SELECT weeknummer, vraag1, antwoord1, vraag2, antwoord2
		 FROM reflecties WHERE weeknummer = ?`, weeknummer,
	).Scan(&reflectie.Weeknummer, &reflectie.Vraag1, &reflectie.Antwoord1, &reflectie.Vraag2, &reflectie.Antwoord2)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &reflectie, nil
}

// GetIngevuldeWeken haalt de weeknummers met een opgeslagen reflectie op.
func GetIngevuldeWeken(db *sql.DB) (map[int]bool, error) {
	rows, err := db.Query(`SELECT weeknummer FROM reflecties ORDER BY weeknummer`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	weken := make(map[int]bool)
	for rows.Next() {
		var week int
		if err := rows.Scan(&week); err != nil {
			return nil, err
		}
		weken[week] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return weken, nil
}
