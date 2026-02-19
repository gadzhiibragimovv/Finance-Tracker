package repository

import (
	"context"
	"fmt"

	"finance-tracker/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TransactionRepository - отвечает за работу с транзакциями в БД
type TransactionRepository struct {
	db *pgxpool.Pool // пул соединений с PostgreSQL
}

// NewTransactionRepository - создаёт новый репозиторий
func NewTransactionRepository(db *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create - сохраняет новую транзакцию в БД
// Возвращает ID созданной транзакции
func (r *TransactionRepository) Create(ctx context.Context, t *models.Transaction) (int64, error) {
	// SQL запрос для вставки данных
	// RETURNING id - вернёт ID созданной записи
	query := `
		INSERT INTO transactions (user_id, amount, type, category, description, date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var id int64
	// Выполняем запрос и получаем ID
	err := r.db.QueryRow(ctx, query,
		t.UserID,
		t.Amount,
		t.Type,
		t.Category,
		t.Description,
		t.Date,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("failed to create transaction: %w", err)
	}

	return id, nil
}

// GetAll - получает все транзакции пользователя из БД
func (r *TransactionRepository) GetAll(ctx context.Context, userID int64) ([]models.Transaction, error) {
	// SQL запрос для получения всех транзакций пользователя
	// ORDER BY date DESC - сортировка по дате (новые первыми)
	query := `
		SELECT id, user_id, amount, type, category, description, date, created_at
		FROM transactions
		WHERE user_id = $1
		ORDER BY date DESC
	`

	// Выполняем запрос
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close() // обязательно закрываем после использования

	// Создаём слайс для результатов
	var transactions []models.Transaction

	// Проходим по всем строкам результата
	for rows.Next() {
		var t models.Transaction

		// Сканируем данные из строки в структуру
		err := rows.Scan(
			&t.ID,
			&t.UserID,
			&t.Amount,
			&t.Type,
			&t.Category,
			&t.Description,
			&t.Date,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}

		// Добавляем транзакцию в список
		transactions = append(transactions, t)
	}

	// Проверяем ошибки после обхода всех строк
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return transactions, nil
}

// GetByID - получает одну транзакцию по ID
func (r *TransactionRepository) GetByID(ctx context.Context, id int64) (*models.Transaction, error) {
	// SQL запрос для получения одной транзакции
	query := `
		SELECT id, user_id, amount, type, category, description, date, created_at
		FROM transactions
		WHERE id = $1
	`

	var t models.Transaction

	// QueryRow - для получения одной строки
	err := r.db.QueryRow(ctx, query, id).Scan(
		&t.ID,
		&t.UserID,
		&t.Amount,
		&t.Type,
		&t.Category,
		&t.Description,
		&t.Date,
		&t.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return &t, nil
}

// Update - обновляет существующую транзакцию
func (r *TransactionRepository) Update(ctx context.Context, t *models.Transaction) error {
	// SQL запрос для обновления данных
	query := `
		UPDATE transactions
		SET amount = $1, type = $2, category = $3, description = $4, date = $5
		WHERE id = $6 AND user_id = $7
	`

	// Выполняем обновление
	result, err := r.db.Exec(ctx, query,
		t.Amount,
		t.Type,
		t.Category,
		t.Description,
		t.Date,
		t.ID,
		t.UserID,
	)

	if err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Проверяем что хотя бы одна строка обновилась
	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("transaction not found")
	}

	return nil
}

// Delete - удаляет транзакцию по ID
func (r *TransactionRepository) Delete(ctx context.Context, id int64, userID int64) error {
	// SQL запрос для удаления
	// WHERE id = $1 AND user_id = $2 - чтобы пользователь мог удалить только свою транзакцию
	query := `
		DELETE FROM transactions
		WHERE id = $1 AND user_id = $2
	`

	// Выполняем удаление
	result, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete transaction: %w", err)
	}

	// Проверяем что хотя бы одна строка удалилась
	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("transaction not found")
	}

	return nil
}
