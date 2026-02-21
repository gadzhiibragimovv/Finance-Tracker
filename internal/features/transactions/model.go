package transactions

import "time"

// Transaction - структура для хранения данных о транзакции
type Transaction struct {
	ID          int64     // уникальный идентификатор
	UserID      int64     // ID пользователя, которому принадлежит транзакция
	Amount      float64   // сумма транзакции (например 100.50)
	Type        string    // тип: "income" (доход) или "expense" (расход)
	Category    string    // категория (например "еда", "транспорт")
	Description string    // описание транзакции
	Date        time.Time // дата транзакции
	CreatedAt   time.Time // когда была создана запись
}
