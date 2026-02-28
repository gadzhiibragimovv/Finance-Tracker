package transactions

import (
	"encoding/json"
	"finance-tracker/internal/middleware"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Handler struct {
	repo *TransactionRepository
}

func NewHandler(repo *TransactionRepository) *Handler {
	return &Handler{repo: repo}
}

// getTransactions - получает транзакции из БД
// Теперь принимает repo как параметр
func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Читаем из БД
	transactions, err := h.repo.GetAll(r.Context(), int64(userID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if transactions == nil {
		transactions = []Transaction{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

// createTransaction - создаёт транзакцию
// Теперь принимает repo как параметр
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var transaction Transaction

	// Читаем JSON из запроса
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	transaction.UserID = int64(userID)

	transaction.CreatedAt = time.Now()

	if transaction.Date.IsZero() {
		transaction.Date = time.Now()
	}

	// Сохраняем в БД
	id, err := h.repo.Create(r.Context(), &transaction)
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
func (h *Handler) GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL параметра
	vars := mux.Vars(r)
	id := vars["id"]

	// Конвертируем string в int64
	transactionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}

	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем транзакцию из БД
	transaction, err := h.repo.GetByID(r.Context(), transactionID)
	if err != nil {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	// Проверяем что транзакция принадлежит текущему пользователю
	if transaction.UserID != int64(userID) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transaction)
}

// updateTransaction - обновляет транзакцию
func (h *Handler) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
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
	var transaction Transaction
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Устанавливаем ID и UserID
	transaction.ID = transactionID
	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	transaction.UserID = int64(userID)

	// Обновляем в БД
	if err := h.repo.Update(r.Context(), &transaction); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем обновленную транзакцию
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transaction)
}

// deleteTransaction - удаляет транзакцию
func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL
	vars := mux.Vars(r)
	id := vars["id"]

	transactionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}

	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Удаляем из БД
	if err := h.repo.Delete(r.Context(), transactionID, int64(userID)); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Возвращаем успешный статус (204 - No Content)
	w.WriteHeader(http.StatusNoContent)
}
