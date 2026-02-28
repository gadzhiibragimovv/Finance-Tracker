package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RunMigrations - создает все необходимые таблицы в базе данных
// ctx - контекст для управления таймаутами и отменой операций
// db - пул соединений с PostgreSQL
func RunMigrations(ctx context.Context, db *pgxpool.Pool) error {

	// Создаём таблицу users
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password TEXT NOT NULL,
		name VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP -- когда запись добавлена в БД
	);
	`

	_, err := db.Exec(ctx, createUsersTable)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// SQL запрос для создания таблицы транзакций
	// CREATE TABLE IF NOT EXISTS - создаст таблицу только если её ещё нет
	query := `
		CREATE TABLE IF NOT EXISTS transactions (
			id BIGSERIAL PRIMARY KEY,           -- уникальный номер транзакции (1, 2, 3...)
			user_id BIGINT NOT NULL,            -- кому принадлежит транзакция
			amount DECIMAL(12, 2) NOT NULL,     -- сумма денег (например 1500.50)
			type VARCHAR(20) NOT NULL,          -- "income" или "expense"
			category VARCHAR(100),              -- категория (еда, транспорт...)
			description TEXT,                   -- описание транзакции
			date DATE NOT NULL,                 -- когда произошла транзакция
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP  -- когда запись добавлена в БД
		);
	`

	// Выполняем SQL запрос в базе данных
	// _ игнорирует результат выполнения (нам не нужны возвращаемые данные)
	_, err = db.Exec(ctx, query)
	if err != nil {
		// Если ошибка - оборачиваем её в понятное сообщение
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil // всё прошло успешно
}
