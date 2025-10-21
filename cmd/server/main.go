// @title Subscription Service API
// @version 1.0
// @description API for managing user subscriptions
// @BasePath /
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/SumburovSN/subscription-service/internal/handlers"
	"github.com/SumburovSN/subscription-service/internal/repo"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	_ "github.com/SumburovSN/subscription-service/docs"
)

// middleware для логирования всех запросов
func loggingMiddleware(logger *logrus.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Infof("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		})
	}
}

func main() {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	logger.SetLevel(logrus.InfoLevel)

	db, err := repo.NewPostgres(dbURL)
	if err != nil {
		logger.Fatalf("cannot connect db: %v", err)
	}
	defer db.Close()

	r := handlers.NewRouter(db.DB, logger)
	// r.Use(loggingMiddleware(logger)) // подключаем middleware логирования

	addr := fmt.Sprintf(":%s", port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// канал для ловли сигналов ОС
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, os.Kill)

	// запускаем сервер в отдельной горутине
	go func() {
		logger.Infof("starting server at %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server exited with error: %v", err)
		}

		// r.Get("/swagger/*", httpSwagger.WrapHandler)
	}()

	// ждем сигнал завершения
	sig := <-stop
	logger.Infof("received signal %v, shutting down server...", sig)

	// создаем контекст с таймаутом для корректного завершения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatalf("server shutdown failed: %v", err)
	}

	logger.Info("server stopped gracefully")
}
