package models

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var database *sql.DB

const DB_HOST_KEY = "DB_HOST"
const DB_PORT_KEY = "DB_PORT"
const DB_PASSWORD_KEY = "DB_PASSWORD"
const DB_USER_KEY = "DB_USER"
const DB_NAME_KEY = "DB_NAME"

func GetDSN() string {
	dbHost := os.Getenv(DB_HOST_KEY)
	dbPort := os.Getenv(DB_PORT_KEY)
	dbUser := os.Getenv(DB_USER_KEY)
	dbPassword := os.Getenv(DB_PASSWORD_KEY)
	dbName := os.Getenv(DB_NAME_KEY)

	return dbUser + ":" + dbPassword + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName
}

func InitDB() error {
	var err error
	database, err = sql.Open("mysql", GetDSN())
	if err != nil {
		return err
	}

	err = database.Ping()
	if err != nil {
		return err
	}

	return nil
}
