package transactions

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// getTransactions - получает транзакции из БД
// Теперь принимает repo как параметр
func GetTransactions(w http.ResponseWriter, r *http.Request, repo *TransactionRepository) {
	userID := int64(1)

	// Читаем из БД
	transactions, err := repo.GetAll(r.Context(), userID)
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
func CreateTransaction(w http.ResponseWriter, r *http.Request, repo *TransactionRepository) {
	var transaction Transaction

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
func GetTransactionByID(w http.ResponseWriter, r *http.Request, repo *TransactionRepository) {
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
func UpdateTransaction(w http.ResponseWriter, r *http.Request, repo *TransactionRepository) {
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
func DeleteTransaction(w http.ResponseWriter, r *http.Request, repo *TransactionRepository) {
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
