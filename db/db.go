package db

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var conn *sql.DB

func Connect() error {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(localhost:3306)/fieldops"
	}

	database, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}

	conn = database
	return nil
}

func DB() *sql.DB {
	return conn
}
