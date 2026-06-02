package db

import (
    "log"
    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

func Connect(dsn string) *sqlx.DB {
    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    log.Println("Database connection established")
    return db
}