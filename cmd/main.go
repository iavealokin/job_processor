package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v3"
	"github.com/iavealokin/job_processor/internal/api/server"
	"github.com/iavealokin/job_processor/internal/config"
	"github.com/iavealokin/job_processor/internal/db"
	"github.com/iavealokin/job_processor/internal/logger"
	"github.com/iavealokin/job_processor/internal/tasks"
	"github.com/iavealokin/job_processor/internal/worker"
)

func main() {
	if err := Main(); err != nil {
		log.Fatal(err)
	}
}

func Main() error {
	ctx, ctxCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer ctxCancel()

	cfg, err := config.MustParseConfig()
	if err != nil {
		return fmt.Errorf("parse config: %s", err)
	}
	serviceLogger := logger.New(cfg.LogLevel)

	database, err := db.New(db.Params{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUsername,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.SSLMode,
	})
	if err != nil {
		return err
	}
	registry := tasks.NewRegistry()

	workerPool := worker.NewPool(worker.PoolParams{
		Workers:      cfg.Workers,
		TaskRegistry: registry,
	})
	go workerPool.Start()
	r := chi.NewMux()
	r.Use(httplog.RequestLogger(serviceLogger.Logger, &httplog.Options{
		RecoverPanics: true,
	}))

	srv, err := server.New(server.Params{
		Db:            database,
		Logger:        serviceLogger,
		WorkerPool:    workerPool,
		Port:          cfg.Port,
		TasksRegistry: registry,
	})
	if err != nil {
		return fmt.Errorf("make server: %s", err)
	}
	r.Route("/", srv.NewController())

	httpSrv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen and serve: %v", err)
		}
	}()
	log.Println("server started on port", cfg.Port)

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server gracefully stopped")
	return nil

	return nil
}
