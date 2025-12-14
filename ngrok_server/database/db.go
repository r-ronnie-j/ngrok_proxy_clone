package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var Db *sql.DB

func InitializeDatabase() {
	databaseConnectionString, hasConnectionString := os.LookupEnv("DATABSE_CONNECTION_STRING")
	if hasConnectionString {
		var err error
		Db, err = sql.Open("mysql", databaseConnectionString)
		if err != nil {
			log.Printf("Failed to connect to the database %s", err)
			return
		}
		err = Db.Ping()
		if err != nil {
			log.Println("The connection to database has failed")
		}
	} else {
		log.Println("There is no env variable for name DATABSE_CONNECTION_STRING ")
	}
}
