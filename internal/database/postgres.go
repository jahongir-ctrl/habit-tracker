package database

import (
	"fmt"
	"github.com/jmoiron/sqlx"
	"log"
)

func connectDB(host, port, user, pass, dbname, sslmode string) *sqlx.DB {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		user, pass, host, port, dbname, sslmode)
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}
	return db
}
