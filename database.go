package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

//go:embed sql/schema.sql
var scriptDB string

func est_conn() (*pgx.Conn, error) {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	_, err = conn.Exec(context.Background(), scriptDB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to apply schema.sql: %v\n", err)
		os.Exit(1)
	}

	return conn, err
}
