package repository

import (
    "database/sql"
    "fmt"

    "github.com/google/uuid"
    "github.com/sirupsen/logrus"
    "subscription-service/internal/model"
)

type SubscriptionRepository struct {
    db  *sql.DB
    log *logrus.Logger
}

func NewSubscriptionRepository(db *sql.DB, log *logrus.Logger) *SubscriptionRepository {
    return &SubscriptionRepository{
        db:  db,
        log: log,
    }
}

func (r *SubscriptionRepository) Create(sub *model.Subscription) error {
    query := `
        INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, created_at, updated_at
    `

    err := r.db.QueryRow(
        query,
        sub.ServiceName,
        sub.Price,
        sub.UserID,
        sub.StartDate,
        sub.EndDate,
    ).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)

    if err != nil {
        r.log.WithError(err).Error("Failed to create subscription")
        return err
    }

    return nil
}

func (r *SubscriptionRepository) GetByID(id uuid.UUID) (*model.Subscription, error) {
    query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        WHERE id = $1
    `

    var sub model.Subscription
    err := r.db.QueryRow(query, id).Scan(
        &sub.ID,
        &sub.ServiceName,
        &sub.Price,
        &sub.UserID,
        &sub.StartDate,
        &sub.EndDate,
        &sub.CreatedAt,
        &sub.UpdatedAt,
    )

    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        r.log.WithError(err).Error("Failed to get subscription by ID")
        return nil, err
    }

    return &sub, nil
}

func (r *SubscriptionRepository) GetAll(limit, offset int) ([]model.Subscription, error) {
    query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `

    rows, err := r.db.Query(query, limit, offset)
    if err != nil {
        r.log.WithError(err).Error("Failed to get all subscriptions")
        return nil, err
    }
    defer rows.Close()

    var subscriptions []model.Subscription
    for rows.Next() {
        var sub model.Subscription
        err := rows.Scan(
            &sub.ID,
            &sub.ServiceName,
            &sub.Price,
            &sub.UserID,
            &sub.StartDate,
            &sub.EndDate,
            &sub.CreatedAt,
            &sub.UpdatedAt,
        )
        if err != nil {
            r.log.WithError(err).Error("Failed to scan subscription")
            return nil, err
        }
        subscriptions = append(subscriptions, sub)
    }

    return subscriptions, nil
}

func (r *SubscriptionRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
    if len(updates) == 0 {
        return nil
    }

    setClause := ""
    args := []interface{}{}
    i := 1

    for key, value := range updates {
        if i > 1 {
            setClause += ", "
        }
        setClause += fmt.Sprintf("%s = $%d", key, i)
        args = append(args, value)
        i++
    }

    args = append(args, id)
    query := fmt.Sprintf(`
        UPDATE subscriptions
        SET %s, updated_at = CURRENT_TIMESTAMP
        WHERE id = $%d
    `, setClause, i)

    result, err := r.db.Exec(query, args...)
    if err != nil {
        r.log.WithError(err).Error("Failed to update subscription")
        return err
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return sql.ErrNoRows
    }

    return nil
}

func (r *SubscriptionRepository) Delete(id uuid.UUID) error {
    query := `DELETE FROM subscriptions WHERE id = $1`

    result, err := r.db.Exec(query, id)
    if err != nil {
        r.log.WithError(err).Error("Failed to delete subscription")
        return err
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return sql.ErrNoRows
    }

    return nil
}

func (r *SubscriptionRepository) GetTotalPriceByPeriod(filter model.SubscriptionFilter) (int, error) {
    query := `
        SELECT COALESCE(SUM(price), 0)
        FROM subscriptions
        WHERE start_date >= $1 AND (end_date <= $2 OR end_date IS NULL)
    `

    args := []interface{}{filter.StartDate, filter.EndDate}

    if filter.UserID != "" {
        userUUID, err := uuid.Parse(filter.UserID)
        if err == nil {
            query += fmt.Sprintf(" AND user_id = $%d", len(args)+1)
            args = append(args, userUUID)
        }
    }

    if filter.ServiceName != "" {
        query += fmt.Sprintf(" AND service_name = $%d", len(args)+1)
        args = append(args, filter.ServiceName)
    }

    var total int
    err := r.db.QueryRow(query, args...).Scan(&total)
    if err != nil {
        r.log.WithError(err).Error("Failed to calculate total price")
        return 0, err
    }

    return total, nil
}

func (r *SubscriptionRepository) ApplyMigrations() error {
    queries := []string{
        `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
        `CREATE TABLE IF NOT EXISTS subscriptions (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            service_name VARCHAR(255) NOT NULL,
            price INTEGER NOT NULL CHECK (price >= 0),
            user_id UUID NOT NULL,
            start_date DATE NOT NULL,
            end_date DATE,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            CHECK (end_date IS NULL OR end_date >= start_date)
        )`,
        `CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id)`,
        `CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name)`,
        `CREATE INDEX IF NOT EXISTS idx_subscriptions_start_date ON subscriptions(start_date)`,
        `CREATE INDEX IF NOT EXISTS idx_subscriptions_end_date ON subscriptions(end_date)`,
    }

    for _, query := range queries {
        _, err := r.db.Exec(query)
        if err != nil {
            r.log.WithError(err).Error("Failed to run migration")
            return err
        }
    }

    return nil
}