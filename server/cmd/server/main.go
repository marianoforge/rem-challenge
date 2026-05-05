package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/remotely-works/frontend-challenge/server/internal/candidate"
	"github.com/remotely-works/frontend-challenge/server/internal/config"
	"github.com/remotely-works/frontend-challenge/server/internal/db"
	"github.com/remotely-works/frontend-challenge/server/internal/storage"
	"github.com/rs/cors"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cancel()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("could not connect to db", slog.String("err", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Error("could not migrate db", slog.String("err", err.Error()))
		os.Exit(1)
	}

	store, err := storage.NewFilesystem(cfg.UploadsDir, cfg.PublicBaseURL, cfg.MaxUploadBytes)
	if err != nil {
		log.Error("could not initialize storage", slog.String("err", err.Error()))
		os.Exit(1)
	}

	repo := candidate.NewPgRepository(pool)

	root := http.NewServeMux()
	root.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadsDir))))
	root.Handle("/", candidate.NewHandler(log, repo, store, cfg.MaxUploadBytes))

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedHeaders: []string{"*"},
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodOptions},
	})

	s := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: c.Handler(root),
	}

	done := make(chan struct{})
	go func() {
		log.Info("listenning on :" + cfg.Port)
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("error running server", slog.String("err", err.Error()))
		}
		close(done)
	}()

	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := s.Shutdown(shutdownCtx); err != nil {
		log.Error("error shutting down server", slog.String("err", err.Error()))
	}

	<-done
}
