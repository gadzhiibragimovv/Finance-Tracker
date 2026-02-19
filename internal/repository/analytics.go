package repository

import (
	"context"

	"finance-tracker/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AnalyticsRepository - работа с аналитикой
type AnalyticsRepository struct {
	db *pgxpool.Pool // пул соединений с БД
}

// NewAnalyticsRepository - создаёт репозиторий аналитики
func NewAnalyticsRepository(db *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

// GetSummary - получает общую статистику пользователя
func (r *AnalyticsRepository) GetSummary(ctx context.Context, userID int64) (*models.Summary, error) {
	var summary models.Summary

	// Запрос 1: Сколько всего заработал (доходы)
	query1 := `SELECT SUM(amount) FROM transactions WHERE user_id = $1 AND type = 'income'`
	r.db.QueryRow(ctx, query1, userID).Scan(&summary.TotalIncome)

	// Запрос 2: Сколько всего потратил (расходы)
	query2 := `SELECT SUM(amount) FROM transactions WHERE user_id = $1 AND type = 'expense'`
	r.db.QueryRow(ctx, query2, userID).Scan(&summary.TotalExpense)

	// Запрос 3: Сколько всего транзакций
	query3 := `SELECT COUNT(*) FROM transactions WHERE user_id = $1`
	r.db.QueryRow(ctx, query3, userID).Scan(&summary.Count)

	// Считаем баланс: заработал минус потратил
	summary.Balance = summary.TotalIncome - summary.TotalExpense

	return &summary, nil
}

// GetByCategory - получает статистику по категориям
func (r *AnalyticsRepository) GetByCategory(ctx context.Context, userID int64, transactionType string) ([]models.CategoryStats, error) {
	// Группируем транзакции по категориям и считаем суммы
	// Например: "Продукты" - 5000, "Транспорт" - 2000
	query := `
		SELECT category, SUM(amount), COUNT(*)
		FROM transactions
		WHERE user_id = $1 AND type = $2
		GROUP BY category
		ORDER BY SUM(amount) DESC
	`

	rows, err := r.db.Query(ctx, query, userID, transactionType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStats

	// Читаем каждую категорию
	for rows.Next() {
		var s models.CategoryStats
		rows.Scan(&s.Category, &s.Amount, &s.Count)
		stats = append(stats, s)
	}

	return stats, nil
}

// GetMonthlyTrends - получает статистику по месяцам
func (r *AnalyticsRepository) GetMonthlyTrends(ctx context.Context, userID int64, months int) ([]models.MonthlyTrend, error) {
	// Группируем транзакции по месяцам
	// Например: "2026-01" - доход 50000, расход 30000
	//           "2026-02" - доход 55000, расход 35000
	query := `
		SELECT 
			TO_CHAR(date, 'YYYY-MM') as month,
			SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END) as income,
			SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END) as expense
		FROM transactions
		WHERE user_id = $1
		GROUP BY month
		ORDER BY month
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []models.MonthlyTrend

	// Читаем каждый месяц
	for rows.Next() {
		var t models.MonthlyTrend
		rows.Scan(&t.Month, &t.Income, &t.Expense)

		// Баланс за месяц
		t.Balance = t.Income - t.Expense

		trends = append(trends, t)
	}

	return trends, nil
}
