# StageLog

StageLog is een terminalprogramma in Go waarmee je stageactiviteiten in een SQLite-database registreert, een weekreflectie invult en leesbare tekst rapporten exporteert.

## Benodigdheden

- Go 1.27.1 of nieuwer
- Windows, macOS of Linux

De SQLite-driver is in Go geschreven; een aparte SQLite-installatie of C-compiler is niet nodig.

## Bouwen

Open de terminal in de projectmap en voer uit:

```powershell
go build -o stagelog.exe .
```

Op macOS/Linux kan de binary bijvoorbeeld `stagelog` heten:

```sh
go build -o stagelog .
```

## Eerste logregel

Op Windows:

```powershell
.\stagelog.exe add 300
.\stagelog.exe add 45 "SQLite-tabellen gekoppeld" "Database"
```

De datum is standaard vandaag. Je kunt ook een datum opgeven:

```powershell
.\stagelog.exe add --date 2026-10-09 30 "Rapportage verbeterd" "Go"
```

De CLI maakt `stagelogboek.db` aan in de map waarin je het programma start. Een logregel bevat datum en minuten. De beschrijving en het leerdoel zijn optioneel; zonder beschrijving wordt `Geen beschrijving opgegeven` gebruikt.

## Logregels tonen

```powershell
.\stagelog.exe list
.\stagelog.exe list 2026-10-09
.\stagelog.exe list --from 2026-10-08 --to 2026-10-09
```

## Logregels verwijderen

Verwijder een logregel op basis van weeknummer en aantal minuten:

```powershell
.\stagelog.exe delete 41 45
```

StageLog toont de overeenkomende regel(s). Als er meerdere overeenkomsten zijn, kies je er één op basis van het ID. Daarna vraagt StageLog om bevestiging voordat de regel wordt verwijderd.

## Reflectie en rapporten

```powershell
.\stagelog.exe reflect 41
.\stagelog.exe report day 2026-10-09
.\stagelog.exe report week 41
.\stagelog.exe report month 2026-10
```

De rapporten worden als `.txt`-bestanden in de huidige map opgeslagen. Het maandrapport zonder maandargument gebruikt de huidige maand.

## Bestanden en inleverproducten

- `main.go`, `db.go`, `go.mod` en `go.sum`: broncode en dependencies.
- `stagelogboek.db` en `schema.sql`: voorbeeldgegevens en SQLite-schema.
- `rapport_dag_2026-10-09.txt`, `rapport_week_41.txt` en `rapport_maand_2026-10.txt`: exportvoorbeelden.
- `docs/`: projectplan, ontwerpen, ERD, testplan, testcases, testresultaten en reflectieverslag.

Je begint met een lege database. Voeg zelf een eerste activiteit toe.

## Commando-overzicht

Voer `.\stagelog.exe help` uit voor de volledige hulptekst. Ongeldige invoer geeft een korte fout op stderr en een exitcode ongelijk aan nul.
