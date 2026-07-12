package dbhandler

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	_ "modernc.org/sqlite"
)

var (
	climbingEntryFilePath = "./merged.csv"
	db *sql.DB
	dateFormatString = "2006-01-02"
)

func nullFloat(s string) any {
    if s == "" {
		return nil
	}

    v, _ := strconv.ParseFloat(s, 64)
    return v
}

func nullStr(s string) any {
    if s == "" {
		return nil
	}

    return s
}

func atoi(s string) any {
    v, _ := strconv.Atoi(s)
    return v
}

func executeStatement(stmt *sql.Stmt, r []string) {
	stmt.Exec(
            r[0],                     // entry_discipline
            r[1],                     // entry_category
            nullFloat(r[2]),          // entry_rank
            nullFloat(r[3]),          // entry_qualification_rank
            r[4],                     // entry_qualification_score
            nullFloat(r[5]),          // entry_semi_final_rank
            r[6],                     // entry_semi_final_score
            nullFloat(r[7]),          // entry_final_rank
            r[8],                     // entry_final_score
            atoi(r[9]),               // athlete_id
            r[10],                    // athlete_firstname
            r[11],                    // athlete_lastname
            r[12],                    // athlete_country
            nullStr(r[13]),           // athlete_birthday
            r[14],                    // athlete_gender
            r[15],                    // athlete_paraclimbing_sport_class
            nullFloat(r[16]),         // athlete_height
            nullFloat(r[17]),         // athlete_speed_personal_best_score
            nullStr(r[18]),           // athlete_speed_personal_best_date
            r[19],                    // athlete_speed_personal_best_round
            atoi(r[20]),              // event_id
            r[21],                    // event_name
            r[22],                    // event_start_date
            r[23],                    // event_end_date
            r[24],                    // event_location
        )
}

func createTable(db *sql.DB) {
	db.Exec(`CREATE TABLE climbing_entries (
		entry_discipline                TEXT NOT NULL,
		entry_category                  TEXT NOT NULL,
		entry_rank                      REAL,
		entry_qualification_rank        REAL,
		entry_qualification_score       TEXT NOT NULL DEFAULT '',
		entry_semi_final_rank           REAL,
		entry_semi_final_score          TEXT NOT NULL DEFAULT '',
		entry_final_rank                REAL,
		entry_final_score               TEXT NOT NULL DEFAULT '',
		athlete_id                      INTEGER NOT NULL,
		athlete_firstname               TEXT NOT NULL,
		athlete_lastname                TEXT NOT NULL,
		athlete_country                 TEXT NOT NULL,
		athlete_birthday                TEXT,
		athlete_gender                  TEXT NOT NULL,
		athlete_paraclimbing_sport_class TEXT NOT NULL DEFAULT '',
		athlete_height                  REAL,
		athlete_speed_personal_best_score REAL,
		athlete_speed_personal_best_date TEXT,
		athlete_speed_personal_best_round TEXT NOT NULL DEFAULT '',
		event_id                        INTEGER NOT NULL,
		event_name                      TEXT NOT NULL,
		event_start_date                TEXT NOT NULL,
		event_end_date                  TEXT NOT NULL,
		event_location                  TEXT NOT NULL
	)`)
}

func insertData(rows [][]string) {
	var err error
	var tx *sql.Tx
	tx, err = db.Begin()
	if err != nil {
		panic("Error while begining transaction")
	}

	var stmt *sql.Stmt
	stmt, err = tx.Prepare(`INSERT INTO climbing_entries VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		panic("Error while preparing insert into statement")
	}

	for _, r := range rows[1:] {
		executeStatement(stmt, r)
    }
    tx.Commit()
}

func InitDBWithData() {
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		panic("Unable to open sqlite in memory: " + err.Error())
	}

	createTable(db)
	rows := getData()
	insertData(rows)

	println("Successfully parsed", len(rows)-1, "rows into in-memory SQLite")
}

func getData() [][]string {
	var file *os.File
	var err error
	file, err = os.Open(climbingEntryFilePath)
	if err != nil {
		panic("Unable to read file: " + climbingEntryFilePath)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		panic("Cannot read csv from file: " + climbingEntryFilePath)
	}

	return rows
}

func GetLatestWinnerName() (string, error) {
	var firstName, lastName string
	err := db.QueryRow(`SELECT athlete_firstname, athlete_lastname
		FROM climbing_entries WHERE entry_rank = 1
		ORDER BY event_start_date DESC LIMIT 1`).Scan(&firstName, &lastName)
	if err != nil {
		return "", err
	}

	return firstName + " " + lastName, nil
}

func GetTopWinners() (string, error) {
	rows, err := db.Query(`SELECT athlete_firstname, athlete_lastname, COUNT(*) as wins
		FROM climbing_entries WHERE entry_rank = 1
		GROUP BY athlete_id ORDER BY wins DESC LIMIT 10`)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var result string
	rank := 1
	for rows.Next() {
		var firstName, lastName string
		var wins int
		if err := rows.Scan(&firstName, &lastName, &wins); err != nil {
			return "", err
		}
		result += fmt.Sprintf("%d. %s %s - %d wins\n", rank, firstName, lastName, wins)
		rank++
	}
	return result, nil
}

func GetLatestEventDate() (string, error) {
	var date string
	err := db.QueryRow(`SELECT MAX(event_start_date) FROM climbing_entries`).Scan(&date)
	if err != nil {
		return "", err
	}

	return date, nil
}
