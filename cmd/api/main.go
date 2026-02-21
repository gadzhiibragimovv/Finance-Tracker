package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"finance-tracker/internal/database"
	"finance-tracker/internal/models"
	"finance-tracker/internal/repository"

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
	transactionRepo := repository.NewTransactionRepository(dbpool)
	analyticsRepo := repository.NewAnalyticsRepository(dbpool)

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

	// Endpoints с замыканием (closure) - передаём repo внутрь
	r.HandleFunc("/api/v1/transactions", func(w http.ResponseWriter, r *http.Request) {
		getTransactions(w, r, transactionRepo)
	}).Methods("GET")

	r.HandleFunc("/api/v1/transactions", func(w http.ResponseWriter, r *http.Request) {
		createTransaction(w, r, transactionRepo)
	}).Methods("POST")

	// GET одной транзакции
	r.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		getTransactionByID(w, r, transactionRepo)
	}).Methods("GET")

	// UPDATE транзакции
	r.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		updateTransaction(w, r, transactionRepo)
	}).Methods("PUT")

	// DELETE транзакции
	r.HandleFunc("/api/v1/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleteTransaction(w, r, transactionRepo)
	}).Methods("DELETE")

	// Общая статистика
	r.HandleFunc("/api/v1/analytics/summary", func(w http.ResponseWriter, r *http.Request) {
		getSummary(w, r, analyticsRepo)
	}).Methods("GET")

	// Статистика по категориям
	r.HandleFunc("/api/v1/analytics/by-category", func(w http.ResponseWriter, r *http.Request) {
		getCategoryStats(w, r, analyticsRepo)
	}).Methods("GET")

	// Тренды по месяцам
	r.HandleFunc("/api/v1/analytics/trends", func(w http.ResponseWriter, r *http.Request) {
		getMonthlyTrends(w, r, analyticsRepo)
	}).Methods("GET")

	// Запуск
	fmt.Printf("Сервер запущен на порту %s\n", port)
	err = http.ListenAndServe(":"+port, r)
	if err != nil {
		log.Fatal("Server error:", err)
	}
}

// getTransactions - получает транзакции из БД
// Теперь принимает repo как параметр
func getTransactions(w http.ResponseWriter, r *http.Request, repo *repository.TransactionRepository) {
	userID := int64(1)

	// Читаем из БД
	transactions, err := repo.GetAll(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if transactions == nil {
		transactions = []models.Transaction{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

// createTransaction - создаёт транзакцию
// Теперь принимает repo как параметр
func createTransaction(w http.ResponseWriter, r *http.Request, repo *repository.TransactionRepository) {
	var transaction models.Transaction

	// Читаем JSON из запроса
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Устанавливаем значения
	transaction.UserID = 1
	transaction.CreatedAt = time.Now()

	if transaction.Date.IsZero() {
		transaction.Date = time.Now()
	}

	// Сохраняем в БД
	id, err := repo.Create(r.Context(), &transaction)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	transaction.ID = id

	// Возвращаем результат
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(transaction)
}

// getTransactionByID - получает одну транзакцию по ID
func getTransactionByID(w http.ResponseWriter, r *http.Request, repo *repository.TransactionRepository) {
	// Получаем ID из URL параметра
	vars := mux.Vars(r)
	id := vars["id"]

	// Конвертируем string в int64
	transactionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}

	// Получаем транзакцию из БД
	transaction, err := repo.GetByID(r.Context(), transactionID)
	if err != nil {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transaction)
}

// updateTransaction - обновляет транзакцию
func updateTransaction(w http.ResponseWriter, r *http.Request, repo *repository.TransactionRepository) {
	// Получаем ID из URL параметра
	vars := mux.Vars(r)
	id := vars["id"]

	// Конвертируем string в int64
	transactionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}

	// Читаем JSON из запроса
	var transaction models.Transaction
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Устанавливаем ID и UserID
	transaction.ID = transactionID
	transaction.UserID = 1

	// Обновляем в БД
	if err := repo.Update(r.Context(), &transaction); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем обновленную транзакцию
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transaction)
}

// deleteTransaction - удаляет транзакцию
func deleteTransaction(w http.ResponseWriter, r *http.Request, repo *repository.TransactionRepository) {
	// Получаем ID из URL
	vars := mux.Vars(r)
	id := vars["id"]

	transactionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}

	userID := int64(1)

	// Удаляем из БД
	if err := repo.Delete(r.Context(), transactionID, userID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Возвращаем успешный статус (204 - No Content)
	w.WriteHeader(http.StatusNoContent)
}

// getSummary - получает общую статистику
func getSummary(w http.ResponseWriter, r *http.Request, repo *repository.AnalyticsRepository) {
	userID := int64(1) // хардкодим пока

	// Получаем статистику из БД
	summary, err := repo.GetSummary(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// getCategoryStats - получает статистику по категориям
func getCategoryStats(w http.ResponseWriter, r *http.Request, repo *repository.AnalyticsRepository) {
	userID := int64(1)

	// Читаем тип из query параметра (?type=expense)
	transactionType := r.URL.Query().Get("type")

	// Если не указан - по умолчанию expense (расходы)
	if transactionType == "" {
		transactionType = "expense"
	}

	// Получаем статистику
	stats, err := repo.GetByCategory(r.Context(), userID, transactionType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if stats == nil {
		stats = []models.CategoryStats{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// getMonthlyTrends - получает тренды по месяцам
func getMonthlyTrends(w http.ResponseWriter, r *http.Request, repo *repository.AnalyticsRepository) {
	userID := int64(1)
	months := 6 // по умолчанию последние 6 месяцев

	// Получаем тренды
	trends, err := repo.GetMonthlyTrends(r.Context(), userID, months)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if trends == nil {
		trends = []models.MonthlyTrend{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trends)
}
