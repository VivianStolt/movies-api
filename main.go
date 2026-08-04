package main

import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
	"fmt"
)



func main() {
    // connect to the SQLite database
    db, err := sql.Open("sqlite3", "./test.db?_pragma=foreign_keys(1)")
    if err != nil {
        fmt.Println(err)
        return
    }

    defer db.Close()

    // create the genre table
    _, err = CreateTable(db)    
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Println("Table Actor was created successfully.")
}

func CreateTable(db *sql.DB) ( sql.Result, error)  {
    sql := `CREATE TABLE IF NOT EXISTS Actor (
        id INTEGER PRIMARY KEY,
        name TEXT NOT NULL,
		birthDate DATE NOT NULL
    );`

	// sql := `DROP TABLE countries;`

    return db.Exec(sql)
}