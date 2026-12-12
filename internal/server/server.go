// Package server wires the database, the game data and the web app together.
package server

import (
	"fmt"
	"io/fs"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/store"
	"github.com/henyxia/satisfactory-megafactory/internal/web"
)

type Server struct {
	router *gin.Engine
	log    *zerolog.Logger
}

// New opens the database at dsn and builds the HTTP server. webFS holds
// templates/ and assets/.
func New(logger *zerolog.Logger, webFS fs.FS, dsn string) (*Server, error) {
	db, err := store.Open(dsn)
	if err != nil {
		return nil, err
	}
	cat, err := catalog.Load(db)
	if err != nil {
		return nil, fmt.Errorf("load game data: %w", err)
	}
	app, err := web.New(db, cat, webFS)
	if err != nil {
		return nil, fmt.Errorf("load templates: %w", err)
	}

	s := &Server{router: gin.New(), log: logger}
	s.router.Use(gin.Recovery(), s.logRequests)
	app.Routes(s.router, webFS)
	logger.Info().Int("recipes", len(cat.Production)).Int("items", len(cat.ItemList)).Msg("game data loaded")
	return s, nil
}

func (s *Server) logRequests(c *gin.Context) {
	start := time.Now()
	c.Next()
	ev := s.log.Info()
	if err := c.Errors.Last(); err != nil {
		ev = s.log.Error().Err(err)
	}
	ev.Str("method", c.Request.Method).
		Str("path", c.Request.RequestURI).
		Int("status", c.Writer.Status()).
		Dur("latency", time.Since(start)).
		Msg("http request")
}

// Run listens on $PORT, or :8080.
func (s *Server) Run() error { return s.router.Run() }
