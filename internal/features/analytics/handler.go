package analytics

import (
	"encoding/json"
	"net/http"
)

// getSummary - получает общую статистику
func GetSummary(w http.ResponseWriter, r *http.Request, repo *AnalyticsRepository) {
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
func GetCategoryStats(w http.ResponseWriter, r *http.Request, repo *AnalyticsRepository) {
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
		stats = []CategoryStats{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// getMonthlyTrends - получает тренды по месяцам
func GetMonthlyTrends(w http.ResponseWriter, r *http.Request, repo *AnalyticsRepository) {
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
		trends = []MonthlyTrend{}
	}

	// Отправляем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trends)
}
