package analytics

import (
	"encoding/json"
	"finance-tracker/internal/middleware"
	"net/http"
)

type Handler struct {
	repo *AnalyticsRepository
}

func NewHandler(repo *AnalyticsRepository) *Handler {
	return &Handler{repo: repo}
}

// getSummary - получает общую статистику
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем статистику из БД
	summary, err := h.repo.GetSummary(r.Context(), int64(userID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// getCategoryStats - получает статистику по категориям
func (h *Handler) GetCategoryStats(w http.ResponseWriter, r *http.Request) {
	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Читаем тип из query параметра (?type=expense)
	transactionType := r.URL.Query().Get("type")

	// Если не указан - по умолчанию expense (расходы)
	if transactionType == "" {
		transactionType = "expense"
	}

	// Получаем статистику
	stats, err := h.repo.GetByCategory(r.Context(), int64(userID), transactionType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if stats == nil {
		stats = []CategoryStats{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// getMonthlyTrends - получает тренды по месяцам
func (h *Handler) GetMonthlyTrends(w http.ResponseWriter, r *http.Request) {
	// Достаём userID из context
	ctx := r.Context()
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	months := 6 // по умолчанию последние 6 месяцев

	// Получаем тренды
	trends, err := h.repo.GetMonthlyTrends(r.Context(), int64(userID), months)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если пусто - возвращаем пустой массив
	if trends == nil {
		trends = []MonthlyTrend{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trends)
}
