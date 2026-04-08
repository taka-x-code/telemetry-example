package main

import (
	"database/sql"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/taka-x-code/telemetry-example/internal/database"
	"github.com/taka-x-code/telemetry-example/internal/server"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	dsn := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	} else {
		if err := db.Ping(); err != nil {
			log.Fatal().Err(err).Msg("Failed to ping database")
		} else {
			log.Info().Msg("Connected to the database successfully")
		}
	}

	repo := database.New(db)
	srv := server.New(repo)
	srv.Run()
}
