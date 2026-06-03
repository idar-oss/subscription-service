package main

import (
    "database/sql"
    "net/http"
    "time"

    _ "github.com/lib/pq"
    "github.com/sirupsen/logrus"
    "subscription-service/internal/config"
    "subscription-service/internal/handler"
    "subscription-service/internal/repository"
    "subscription-service/internal/service"
)

func main() {
    log := logrus.New()
    log.SetFormatter(&logrus.JSONFormatter{})
    log.SetLevel(logrus.InfoLevel)

    log.Info("Starting subscription service")

    cfg, err := config.Load()
    if err != nil {
        log.WithError(err).Fatal("Failed to load config")
    }

    db, err := sql.Open("postgres", cfg.GetDBConnString())
    if err != nil {
        log.WithError(err).Fatal("Failed to connect to database")
    }
    defer db.Close()

    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)

    if err := db.Ping(); err != nil {
        log.WithError(err).Fatal("Failed to ping database")
    }

    log.Info("Connected to database successfully")

    subscriptionRepo := repository.NewSubscriptionRepository(db, log)
    if err := subscriptionRepo.ApplyMigrations(); err != nil {
        log.WithError(err).Fatal("Failed to apply migrations")
    }

    subscriptionService := service.NewSubscriptionService(subscriptionRepo, log)
    subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService, log)

    mux := http.NewServeMux()

    mux.HandleFunc("POST /subscriptions", subscriptionHandler.Create)
    mux.HandleFunc("GET /subscriptions/", subscriptionHandler.GetByID)
    mux.HandleFunc("GET /subscriptions", subscriptionHandler.GetAll)
    mux.HandleFunc("PUT /subscriptions/", subscriptionHandler.Update)
    mux.HandleFunc("DELETE /subscriptions/", subscriptionHandler.Delete)
    mux.HandleFunc("GET /subscriptions/total-price", subscriptionHandler.GetTotalPrice)

    server := &http.Server{
        Addr:         cfg.GetServerAddr(),
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.WithField("port", cfg.ServerPort).Info("Starting server")

    if err := server.ListenAndServe(); err != nil {
        log.WithError(err).Fatal("Server failed to start")
    }
}