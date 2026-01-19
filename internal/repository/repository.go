package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"webServerGoSubscription/internal/models"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Add(ctx context.Context, subs *models.Subscription) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	query := `
        INSERT INTO subscriptions 
            (service_name, price, user_id, start_date)
        VALUES 
            ($1, $2, $3, $4)
        RETURNING id
    `

	err = tx.QueryRowContext(ctx, query,
		subs.ServiceName,
		subs.Price,
		subs.UserID,
		subs.StartDate,
	).Scan(&subs.ID)
	if err != nil {
		return fmt.Errorf("failed to insert subscription: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date
		FROM subscriptions
		WHERE id=$1
	`

	var subs models.Subscription
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subs.ID,
		&subs.ServiceName,
		&subs.Price,
		&subs.UserID,
		&subs.StartDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &subs, nil
}

func (r *Repository) GetListByUserId(ctx context.Context, userID uuid.UUID) ([]models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date
		FROM subscriptions
		WHERE user_id = $1
		ORDER BY start_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscriptions list: %w", err)
	}
	defer rows.Close()

	var subscriptions []models.Subscription
	for rows.Next() {
		var subs models.Subscription
		err := rows.Scan(
			&subs.ID,
			&subs.ServiceName,
			&subs.Price,
			&subs.UserID,
			&subs.StartDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, subs)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (r *Repository) Update(ctx context.Context, subs *models.Subscription) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	query := `
        UPDATE subscriptions
        SET service_name = $1,
            price = $2,
            user_id = $3,
            start_date = $4
        WHERE id = $5
    `

	res, err := tx.ExecContext(ctx, query,
		subs.ServiceName,
		subs.Price,
		subs.UserID,
		subs.StartDate,
		subs.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("subscription with id %d not found", subs.ID)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	query := `DELETE FROM subscriptions WHERE id = $1`

	res, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("subscription with id %d not found", id)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) GetSumByUserID(ctx context.Context, userID uuid.UUID, serviceName, startDateStr string) (float64, error) {
	var total float64

	query := "SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE user_id = $1"
	args := []interface{}{userID}
	argIndex := 2

	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIndex)
		args = append(args, "%"+serviceName+"%")
		argIndex++
	}

	if startDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			return 0, fmt.Errorf("invalid start_date: %w", err)
		}
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}

	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to sum prices: %w", err)
	}

	return total, nil
}
