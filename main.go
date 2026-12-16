package main

import (
	"bufio"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Fout:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		toonHulp()
		return nil
	}

	switch args[0] {
	case "add":
		db, err := InitDB()
		if err != nil {
			return fmt.Errorf("database openen: %w", err)
		}
		defer db.Close()
		return voegLogToe(db, args[1:])
	case "list":
		db, err := InitDB()
		if err != nil {
			return fmt.Errorf("database openen: %w", err)
		}
		defer db.Close()
		return toonLogs(db, args[1:])
	case "delete":
		db, err := InitDB()
		if err != nil {
			return fmt.Errorf("database openen: %w", err)
		}
		defer db.Close()
		return verwijderLogregels(db, args[1:], bufio.NewReader(os.Stdin), os.Stdout)
	case "reflect":
		db, err := InitDB()
		if err != nil {
			return fmt.Errorf("database openen: %w", err)
		}
		defer db.Close()
		return maakReflectie(db, args[1:])
	case "report":
		db, err := InitDB()
		if err != nil {
			return fmt.Errorf("database openen: %w", err)
		}
		defer db.Close()
		return maakRapport(db, args[1:])
	default:
		toonHulp()
		return fmt.Errorf("onbekend commando %q", args[0])
	}
}

func voegLogToe(db *sql.DB, args []string) error {
	flags := flag.NewFlagSet("add", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	datumFlag := flags.String("date", "", "datum in JJJJ-MM-DD-formaat")
	if err := flags.Parse(args); err != nil {
		return errors.New(`gebruik: stagelog add [--date JJJJ-MM-DD] <minuten> ["beschrijving" ["leerdoel"]]`)
	}
	positie := flags.Args()
	if len(positie) < 1 || len(positie) > 3 {
		return errors.New(`gebruik: stagelog add [--date JJJJ-MM-DD] <minuten> ["beschrijving" ["leerdoel"]]`)
	}

	minuten, err := strconv.Atoi(positie[0])
	if err != nil || minuten <= 0 {
		return errors.New("minuten moet een getal groter dan 0 zijn")
	}
	beschrijving := "Geen beschrijving opgegeven"
	if len(positie) >= 2 && strings.TrimSpace(positie[1]) != "" {
		beschrijving = strings.TrimSpace(positie[1])
	}

	leerdoel := ""
	if len(positie) == 3 {
		leerdoel = strings.TrimSpace(positie[2])
	}

	datum := time.Now().Format("2006-01-02")
	if *datumFlag != "" {
		if _, err := time.Parse("2006-01-02", *datumFlag); err != nil {
			return errors.New("datum moet het formaat JJJJ-MM-DD hebben, bijvoorbeeld 2026-10-09")
		}
		datum = *datumFlag
	}
	parsedDatum, _ := time.Parse("2006-01-02", datum)
	_, week := parsedDatum.ISOWeek()

	if err := AddLog(db, datum, week, minuten, beschrijving, leerdoel); err != nil {
		return fmt.Errorf("logregel opslaan: %w", err)
	}
	fmt.Printf("Logregel toegevoegd: %s, week %d, %d minuten.\n", datum, week, minuten)
	return nil
}

func toonLogs(db *sql.DB, args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	vanaf := flags.String("from", "", "eerste datum van de periode (inclusief)")
	tot := flags.String("to", "", "laatste datum van de periode (inclusief)")
	if err := flags.Parse(args); err != nil {
		return errors.New("gebruik: stagelog list [datum] of stagelog list --from JJJJ-MM-DD --to JJJJ-MM-DD")
	}
	positie := flags.Args()
	var logs []LogRegel
	var err error
	switch {
	case *vanaf != "" || *tot != "":
		if len(positie) != 0 || *vanaf == "" || *tot == "" {
			return errors.New("geef zowel --from als --to op, zonder losse datum")
		}
		if err := controleerDatum(*vanaf); err != nil {
			return err
		}
		if err := controleerDatum(*tot); err != nil {
			return err
		}
		if *vanaf > *tot {
			return errors.New("de begindatum mag niet na de einddatum liggen")
		}
		logs, err = GetLogsByPeriod(db, *vanaf, *tot)
	case len(positie) == 1:
		if err := controleerDatum(positie[0]); err != nil {
			return err
		}
		logs, err = GetLogs(db, positie[0])
	case len(positie) == 0:
		logs, err = GetLogs(db, "")
	default:
		return errors.New("gebruik: stagelog list [datum] of stagelog list --from JJJJ-MM-DD --to JJJJ-MM-DD")
	}
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	if len(logs) == 0 {
		fmt.Println("Geen logregels gevonden.")
		return nil
	}

	totaal := 0
	fmt.Println("--- STAGELOGBOEK ---")
	for _, log := range logs {
		fmt.Printf("[%s] Week %d - %d min - %s", log.Datum, log.Weeknummer, log.Minuten, log.Beschrijving)
		if log.Leerdoel != "" {
			fmt.Printf(" (Leerdoel: %s)", log.Leerdoel)
		}
		fmt.Println()
		totaal += log.Minuten
	}
	fmt.Printf("Totaal: %d minuten\n", totaal)
	return nil
}

func verwijderLogregels(db *sql.DB, args []string, reader *bufio.Reader, writer io.Writer) error {
	if len(args) != 2 {
		return errors.New("gebruik: stagelog delete <weeknummer> <minuten>")
	}
	week, err := strconv.Atoi(args[0])
	if err != nil || week < 1 || week > 53 {
		return errors.New("weeknummer moet tussen 1 en 53 liggen")
	}
	minuten, err := strconv.Atoi(args[1])
	if err != nil || minuten <= 0 {
		return errors.New("minuten moet een getal groter dan 0 zijn")
	}

	logs, err := GetLogsByWeekAndMinutes(db, week, minuten)
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	if len(logs) == 0 {
		fmt.Fprintln(writer, "Geen logregels gevonden voor deze week en dit aantal minuten.")
		return nil
	}

	fmt.Fprintln(writer, "Gevonden logregels:")
	for _, log := range logs {
		fmt.Fprintf(writer, "ID %d: [%s] Week %d - %d min - %s", log.ID, log.Datum, log.Weeknummer, log.Minuten, log.Beschrijving)
		if log.Leerdoel != "" {
			fmt.Fprintf(writer, " (Leerdoel: %s)", log.Leerdoel)
		}
		fmt.Fprintln(writer)
	}

	geselecteerdeLog := logs[0]
	if len(logs) > 1 {
		fmt.Fprint(writer, "Welk ID wil je verwijderen? ")
		keuze, err := leesRegel(reader)
		if err != nil {
			return fmt.Errorf("keuze lezen: %w", err)
		}
		id, err := strconv.Atoi(keuze)
		if err != nil {
			return errors.New("voer een geldig ID uit de lijst in")
		}
		gevonden := false
		for _, log := range logs {
			if log.ID == id {
				geselecteerdeLog = log
				gevonden = true
				break
			}
		}
		if !gevonden {
			return errors.New("het gekozen ID hoort niet bij de gevonden logregels")
		}
	}

	fmt.Fprintf(writer, "Weet je zeker dat je logregel %d wilt verwijderen? (ja/nee): ", geselecteerdeLog.ID)
	bevestiging, err := leesRegel(reader)
	if err != nil {
		return fmt.Errorf("bevestiging lezen: %w", err)
	}
	switch strings.ToLower(bevestiging) {
	case "ja", "j", "yes", "y":
	case "nee", "n", "no":
		fmt.Fprintln(writer, "Verwijderen geannuleerd.")
		return nil
	default:
		return errors.New("antwoord met ja of nee")
	}

	verwijderd, err := DeleteLog(db, geselecteerdeLog)
	if err != nil {
		return fmt.Errorf("logregel verwijderen: %w", err)
	}
	if !verwijderd {
		return errors.New("logregel is intussen gewijzigd of verwijderd; er is niets verwijderd")
	}
	fmt.Fprintf(writer, "Logregel %d verwijderd.\n", geselecteerdeLog.ID)
	return nil
}

func leesRegel(reader *bufio.Reader) (string, error) {
	regel, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	if err == io.EOF && regel == "" {
		return "", io.ErrUnexpectedEOF
	}
	return strings.TrimSpace(regel), nil
}

func maakReflectie(db *sql.DB, args []string) error {
	if len(args) != 1 {
		return errors.New("gebruik: stagelog reflect <weeknummer>")
	}
	week, err := strconv.Atoi(args[0])
	if err != nil || week < 1 || week > 53 {
		return errors.New("weeknummer moet tussen 1 en 53 liggen")
	}
	logs, err := GetLogsByWeek(db, week)
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	if len(logs) == 0 {
		return errors.New("er staan geen logregels in deze week; een reflectie kan daarom niet worden gestart")
	}

	langste := logs[0]
	dagTotalen := make(map[string]int)
	doelTotalen := make(map[string]int)
	for _, log := range logs {
		if log.Minuten > langste.Minuten {
			langste = log
		}
		dagTotalen[log.Datum] += log.Minuten
		if log.Leerdoel != "" {
			doelTotalen[log.Leerdoel]++
		}
	}
	vraag1 := fmt.Sprintf("Wat heb je geleerd bij '%s' (%d minuten)?", langste.Beschrijving, langste.Minuten)
	vraag2 := reflectieVraag2(logs, dagTotalen, doelTotalen)

	reader := bufio.NewReader(os.Stdin)
	antwoord1, err := leesAntwoord(reader, vraag1)
	if err != nil {
		return err
	}
	antwoord2, err := leesAntwoord(reader, vraag2)
	if err != nil {
		return err
	}
	if err := SaveReflectie(db, week, vraag1, antwoord1, vraag2, antwoord2); err != nil {
		return fmt.Errorf("reflectie opslaan: %w", err)
	}
	fmt.Printf("Weekreflectie voor week %d opgeslagen.\n", week)
	return nil
}

func reflectieVraag2(logs []LogRegel, dagTotalen, doelTotalen map[string]int) string {
	meestVoorkomendDoel := ""
	meesteDoelTellingen := 0
	for _, log := range logs {
		if doelTotalen[log.Leerdoel] > meesteDoelTellingen {
			meestVoorkomendDoel = log.Leerdoel
			meesteDoelTellingen = doelTotalen[log.Leerdoel]
		}
	}
	if meestVoorkomendDoel != "" {
		return fmt.Sprintf("Wat wil je volgende week als volgende stap doen voor je leerdoel '%s'?", meestVoorkomendDoel)
	}

	meestTijd := 0
	meesteTijdDag := ""
	for _, log := range logs {
		if dagTotalen[log.Datum] > meestTijd {
			meestTijd = dagTotalen[log.Datum]
			meesteTijdDag = log.Datum
		}
	}
	return fmt.Sprintf("Wat was je belangrijkste resultaat op %s, de dag waaraan je deze week de meeste tijd besteedde (%d minuten)?", meesteTijdDag, meestTijd)
}

func leesAntwoord(reader *bufio.Reader, vraag string) (string, error) {
	fmt.Printf("\n%s\nJouw antwoord: ", vraag)
	antwoord, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("antwoord lezen: %w", err)
	}
	antwoord = strings.TrimSpace(antwoord)
	if antwoord == "" {
		return "", errors.New("een reflectieantwoord mag niet leeg zijn")
	}
	return antwoord, nil
}

func maakRapport(db *sql.DB, args []string) error {
	if len(args) < 1 {
		return errors.New("gebruik: stagelog report day|week|month ...")
	}
	switch args[0] {
	case "day":
		if len(args) != 2 {
			return errors.New("gebruik: stagelog report day JJJJ-MM-DD")
		}
		if err := controleerDatum(args[1]); err != nil {
			return err
		}
		return dagRapport(db, args[1])
	case "week":
		if len(args) != 2 {
			return errors.New("gebruik: stagelog report week <weeknummer>")
		}
		week, err := strconv.Atoi(args[1])
		if err != nil || week < 1 || week > 53 {
			return errors.New("weeknummer moet tussen 1 en 53 liggen")
		}
		return weekRapport(db, week)
	case "month":
		if len(args) > 2 {
			return errors.New("gebruik: stagelog report month [JJJJ-MM]")
		}
		maand := time.Now().Format("2006-01")
		if len(args) == 2 {
			maand = args[1]
		}
		return maandRapport(db, maand)
	default:
		return errors.New("rapporttype moet day, week of month zijn")
	}
}

func dagRapport(db *sql.DB, datum string) error {
	logs, err := GetLogs(db, datum)
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	var inhoud strings.Builder
	fmt.Fprintf(&inhoud, "STAGELOGBOEK - DAGRAPPORT %s\n", datum)
	fmt.Fprintln(&inhoud, strings.Repeat("=", 42))
	totaal := 0
	if len(logs) == 0 {
		fmt.Fprintln(&inhoud, "Geen logregels gevonden.")
	}
	for _, log := range logs {
		fmt.Fprintf(&inhoud, "- %d min: %s", log.Minuten, log.Beschrijving)
		if log.Leerdoel != "" {
			fmt.Fprintf(&inhoud, " (Leerdoel: %s)", log.Leerdoel)
		}
		fmt.Fprintln(&inhoud)
		totaal += log.Minuten
	}
	fmt.Fprintln(&inhoud, strings.Repeat("-", 42))
	fmt.Fprintf(&inhoud, "TOTAAL: %d minuten\n", totaal)
	bestandsnaam := "rapport_dag_" + datum + ".txt"
	return schrijfRapport(bestandsnaam, inhoud.String())
}

func weekRapport(db *sql.DB, week int) error {
	logs, err := GetLogsByWeek(db, week)
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	if len(logs) == 0 {
		return errors.New("er staan geen logregels in deze week")
	}
	reflectie, err := GetReflectie(db, week)
	if err != nil {
		return fmt.Errorf("reflectie ophalen: %w", err)
	}

	var inhoud strings.Builder
	fmt.Fprintf(&inhoud, "STAGELOGBOEK - WEEKRAPPORT WEEK %d\n", week)
	fmt.Fprintln(&inhoud, strings.Repeat("=", 42))
	dagTotalen := make(map[string]int)
	totaal := 0
	laatsteDatum := ""
	for _, log := range logs {
		if log.Datum != laatsteDatum {
			if laatsteDatum != "" {
				fmt.Fprintf(&inhoud, "  Dagtotaal: %d minuten\n\n", dagTotalen[laatsteDatum])
			}
			laatsteDatum = log.Datum
			fmt.Fprintf(&inhoud, "\n%s\n", log.Datum)
		}
		fmt.Fprintf(&inhoud, "  - %d min: %s", log.Minuten, log.Beschrijving)
		if log.Leerdoel != "" {
			fmt.Fprintf(&inhoud, " (Leerdoel: %s)", log.Leerdoel)
		}
		fmt.Fprintln(&inhoud)
		dagTotalen[log.Datum] += log.Minuten
		totaal += log.Minuten
	}
	fmt.Fprintf(&inhoud, "  Dagtotaal: %d minuten\n", dagTotalen[laatsteDatum])
	fmt.Fprintln(&inhoud, strings.Repeat("-", 42))
	fmt.Fprintf(&inhoud, "WEEK TOTAAL: %d minuten\n", totaal)
	if reflectie != nil {
		fmt.Fprintln(&inhoud, "\nWEEKREFLECTIE")
		fmt.Fprintf(&inhoud, "Vraag: %s\nAntwoord: %s\n\n", reflectie.Vraag1, reflectie.Antwoord1)
		fmt.Fprintf(&inhoud, "Vraag: %s\nAntwoord: %s\n", reflectie.Vraag2, reflectie.Antwoord2)
	} else {
		fmt.Fprintln(&inhoud, "\nWeekreflectie: nog niet ingevuld.")
	}
	return schrijfRapport(fmt.Sprintf("rapport_week_%d.txt", week), inhoud.String())
}

func maandRapport(db *sql.DB, maand string) error {
	start, err := time.Parse("2006-01", maand)
	if err != nil {
		return errors.New("maand moet het formaat JJJJ-MM hebben, bijvoorbeeld 2026-10")
	}
	van := start.Format("2006-01-02")
	tot := start.AddDate(0, 1, -1).Format("2006-01-02")
	logs, err := GetLogsByPeriod(db, van, tot)
	if err != nil {
		return fmt.Errorf("logregels ophalen: %w", err)
	}
	reflecties, err := GetIngevuldeWeken(db)
	if err != nil {
		return fmt.Errorf("weekreflecties ophalen: %w", err)
	}

	weekTotalen := make(map[string]int)
	weeknummers := make(map[string]int)
	leerdoelTotalen := make(map[string]int)
	totaal := 0
	for _, log := range logs {
		datum, _ := time.Parse("2006-01-02", log.Datum)
		jaar, week := datum.ISOWeek()
		weekKey := fmt.Sprintf("%04d-W%02d", jaar, week)
		weekTotalen[weekKey] += log.Minuten
		weeknummers[weekKey] = week
		if log.Leerdoel != "" {
			leerdoelTotalen[log.Leerdoel] += log.Minuten
		}
		totaal += log.Minuten
	}

	var inhoud strings.Builder
	fmt.Fprintf(&inhoud, "STAGELOGBOEK - MAANDRAPPORT %s\n", maand)
	fmt.Fprintln(&inhoud, strings.Repeat("=", 42))
	fmt.Fprintln(&inhoud, "\nTOTALEN PER WEEK")
	weken := make([]string, 0, len(weekTotalen))
	for week := range weekTotalen {
		weken = append(weken, week)
	}
	sort.Strings(weken)
	if len(weken) == 0 {
		fmt.Fprintln(&inhoud, "Geen logregels gevonden.")
	}
	for _, weekKey := range weken {
		week := weeknummers[weekKey]
		status := "nog niet ingevuld"
		if reflecties[week] {
			status = "ingevuld"
		}
		fmt.Fprintf(&inhoud, "- %s: %d minuten (reflectie: %s)\n", weekKey, weekTotalen[weekKey], status)
	}
	fmt.Fprintln(&inhoud, "\nTOTALEN PER LEERDOEL")
	doelen := make([]string, 0, len(leerdoelTotalen))
	for doel := range leerdoelTotalen {
		doelen = append(doelen, doel)
	}
	sort.Strings(doelen)
	if len(doelen) == 0 {
		fmt.Fprintln(&inhoud, "Geen leerdoelen geregistreerd.")
	}
	for _, doel := range doelen {
		fmt.Fprintf(&inhoud, "- %s: %d minuten\n", doel, leerdoelTotalen[doel])
	}
	fmt.Fprintln(&inhoud, strings.Repeat("-", 42))
	fmt.Fprintf(&inhoud, "TOTAAL IN %s: %d minuten\n", maand, totaal)
	return schrijfRapport("rapport_maand_"+maand+".txt", inhoud.String())
}

func schrijfRapport(bestandsnaam, inhoud string) error {
	if err := os.WriteFile(bestandsnaam, []byte(inhoud), 0644); err != nil {
		return fmt.Errorf("rapportbestand %s schrijven: %w", bestandsnaam, err)
	}
	fmt.Printf("Rapport opgeslagen: %s\n", bestandsnaam)
	return nil
}

func controleerDatum(datum string) error {
	if _, err := time.Parse("2006-01-02", datum); err != nil {
		return errors.New("datum moet het formaat JJJJ-MM-DD hebben, bijvoorbeeld 2026-10-09")
	}
	return nil
}

func toonHulp() {
	fmt.Println(`StageLog - stageboek in de terminal

Gebruik:
  stagelog add [--date JJJJ-MM-DD] <minuten> ["beschrijving" ["leerdoel"]]
  stagelog list [datum]
  stagelog list --from JJJJ-MM-DD --to JJJJ-MM-DD
  stagelog delete <weeknummer> <minuten>
  stagelog reflect <weeknummer>
  stagelog report day <JJJJ-MM-DD>
  stagelog report week <weeknummer>
  stagelog report month [JJJJ-MM]
  stagelog help

Voorbeelden:
  stagelog add 300
  stagelog add 45 "SQLite-tabellen gekoppeld" "Database"
  stagelog add --date 2026-10-09 30 "Rapportage verbeterd" "Go"
  stagelog list 2026-10-09
  stagelog delete 41 45
  stagelog report day 2026-10-09`)
}
