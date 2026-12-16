-- Tabellen die StageLog bij de eerste start aanmaakt.
CREATE TABLE IF NOT EXISTS logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    datum TEXT NOT NULL,
    weeknummer INTEGER NOT NULL,
    minuten INTEGER NOT NULL CHECK (minuten > 0),
    beschrijving TEXT NOT NULL CHECK (length(trim(beschrijving)) > 0),
    leerdoel TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS reflecties (
    weeknummer INTEGER PRIMARY KEY,
    vraag1 TEXT NOT NULL,
    antwoord1 TEXT NOT NULL,
    vraag2 TEXT NOT NULL,
    antwoord2 TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_logs_datum ON logs(datum);
CREATE INDEX IF NOT EXISTS idx_logs_weeknummer ON logs(weeknummer);
