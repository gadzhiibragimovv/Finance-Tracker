package analytics

// Summary - общая статистика по финансам
type Summary struct {
	TotalIncome  float64 `json:"total_income"`  // общий доход
	TotalExpense float64 `json:"total_expense"` // общие расходы
	Balance      float64 `json:"balance"`       // баланс (доход - расход)
	Count        int     `json:"count"`         // количество транзакций
}

// CategoryStats - статистика по одной категории
type CategoryStats struct {
	Category string  `json:"category"` // название категории
	Amount   float64 `json:"amount"`   // общая сумма
	Count    int     `json:"count"`    // количество транзакций
}

// MonthlyTrend - статистика за один месяц
type MonthlyTrend struct {
	Month   string  `json:"month"`   // месяц (например "2026-02")
	Income  float64 `json:"income"`  // доход за месяц
	Expense float64 `json:"expense"` // расход за месяц
	Balance float64 `json:"balance"` // баланс за месяц
}
