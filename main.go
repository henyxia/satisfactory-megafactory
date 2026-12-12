package main

import (
	"embed"
	"io/fs"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/henyxia/satisfactory-megafactory/internal/server"
)

//go:embed web
var embedded embed.FS

func main() {
	logger := log.Output(zerolog.ConsoleWriter{Out: os.Stderr}).With().Logger()
	logger.Info().Msg("Satisfactory Megafactory starting")

	webFS, err := fs.Sub(embedded, "web")
	if err != nil {
		logger.Fatal().Err(err).Msg("unable to read embedded files")
	}

	dsn := os.Getenv("MEGAFACTORY_DB")
	if dsn == "" {
		dsn = "megafactory.db"
	}

	srv, err := server.New(&logger, webFS, dsn)
	if err != nil {
		logger.Fatal().Err(err).Msg("unable to create server")
	}
	if err := srv.Run(); err != nil {
		logger.Fatal().Err(err).Msg("server stopped")
	}
}
