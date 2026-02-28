package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"finance-tracker/internal/database"
	"finance-tracker/internal/features/analytics"
	"finance-tracker/internal/features/auth"
	"finance-tracker/internal/features/transactions"
	"finance-tracker/internal/middleware"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Загрузка .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Подключение к БД
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbpool.Close()

	// Проверка соединения
	if err := dbpool.Ping(context.Background()); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	log.Println("Successfully connected to PostgreSQL!")

	// Миграции
	if err := database.RunMigrations(context.Background(), dbpool); err != nil {
		log.Fatalf("Failed to run migrations: %v\n", err)
	}
	log.Println("Migrations completed!")

	// Создаём репозиторий
	transactionRepo := transactions.NewTransactionRepository(dbpool)
	analyticsRepo := analytics.NewAnalyticsRepository(dbpool)
	authRepo := auth.NewRepository(dbpool)

	// Создаём handlers
	authHandler := auth.NewHandler(authRepo)

	// Читаем порт
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Роутер
	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Auth endpoints (БЕЗ авторизации - публичные)
	r.HandleFunc("/api/v1/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/api/v1/auth/login", authHandler.Login).Methods("POST")

	// Создаём подроутер для защищённых маршрутов
	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.AuthMiddleware)

	// Transactions endpoints
	auth.HandleFunc("/api/v1/transactions", func(w http.ResponseWriter, r *http.Request) {
		transactions.GetTransactions(w, r, transactionRepo)
	}).Methods("GET")

	auth.HandleFunc("/api/v1/transactions", func(w http.ResponseWriter, r *http.Request) {
		transactions.CreateTransaction(w, r, transactionRepo)
	}).Methods("POST")

	auth.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		transactions.GetTransactionByID(w, r, transactionRepo)
	}).Methods("GET")

	auth.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		transactions.UpdateTransaction(w, r, transactionRepo)
	}).Methods("PUT")

	auth.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		transactions.DeleteTransaction(w, r, transactionRepo)
	}).Methods("DELETE")

	// Analytics endpoints
	auth.HandleFunc("/api/v1/analytics/summary", func(w http.ResponseWriter, r *http.Request) {
		analytics.GetSummary(w, r, analyticsRepo)
	}).Methods("GET")

	auth.HandleFunc("/api/v1/analytics/by-category", func(w http.ResponseWriter, r *http.Request) {
		analytics.GetCategoryStats(w, r, analyticsRepo)
	}).Methods("GET")

	auth.HandleFunc("/api/v1/analytics/trends", func(w http.ResponseWriter, r *http.Request) {
		analytics.GetMonthlyTrends(w, r, analyticsRepo)
	}).Methods("GET")

	// Запуск
	fmt.Printf("Сервер запущен на порту %s\n", port)
	err = http.ListenAndServe(":"+port, r)
	if err != nil {
		log.Fatal("Server error:", err)
	}
}
