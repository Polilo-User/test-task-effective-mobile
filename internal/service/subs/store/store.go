package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/model"
	"github.com/Polilo-User/test-task-effective-mobile/internal/utils"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Store {
	return &Store{
		db: db,
	}
}

func (s *Store) CreateSubscription(ctx context.Context, sub *model.Sub) (*model.Sub, error) {
	var createdSub model.Sub
	var startDate time.Time
	var endDate sql.NullTime
	startDate, err := utils.ToTimestamp(*sub.StartDate)
	err = s.db.QueryRow(ctx,
		`INSERT INTO subscriptions (user_id, service_name, price, start_date) 
			VALUES ($1, $2, $3, $4) 
			RETURNING id, user_id, service_name, price, start_date, end_date, created_at, updated_at`,
		sub.UserID,
		sub.ServiceName,
		sub.Price,
		startDate,
	).Scan(&createdSub.ID, &createdSub.UserID, &createdSub.ServiceName, &createdSub.Price, &startDate, &endDate, &createdSub.CreatedAt, &createdSub.UpdatedAt)
	if err != nil {
		return nil, err
	}

	sdt := startDate.Format("2006-01-02")
	createdSub.StartDate = &sdt
	if endDate.Valid {
		edt := endDate.Time.Format("2006-01-02")
		createdSub.EndDate = &edt
	}
	return &createdSub, nil
}

func (s *Store) GetSubscription(ctx context.Context, ID string) (*model.Sub, error) {
	var sub model.Sub
	var startDate time.Time
	var endDate sql.NullTime
	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, service_name, price, start_date, end_date, created_at, updated_at 
			FROM subscriptions WHERE id = $1`,
		ID,
	).Scan(&sub.ID, &sub.UserID, &sub.ServiceName, &sub.Price, &startDate, &endDate, &sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		return nil, err
	}

	sdt := startDate.Format("2006-01-02")
	sub.StartDate = &sdt
	if endDate.Valid {
		edt := endDate.Time.Format("2006-01-02")
		sub.EndDate = &edt
	}

	return &sub, nil
}

func (s *Store) DeleteSubscription(ctx context.Context, ID string) error {
	_, err := s.db.Exec(ctx,
		`DELETE FROM subscriptions WHERE id = $1`,
		ID,
	)
	return err
}

func (s *Store) UpdateSubscription(ctx context.Context, ID string, sub *model.Sub) (*model.Sub, error) {
	var newSub model.Sub
	var dbStartDate time.Time
	var endDate sql.NullTime
	var startDatePtr *time.Time

	if sub.StartDate != nil {
		t, err := utils.ToTimestamp(*sub.StartDate)
		if err != nil {
			return nil, err
		}
		startDatePtr = &t
	}

	err := s.db.QueryRow(ctx,
		`UPDATE subscriptions 
		SET service_name = COALESCE($1, service_name),
			price        = COALESCE($2, price),
			start_date   = COALESCE($3, start_date),
			updated_at   = NOW()
		WHERE id = $4 
		RETURNING id, user_id, service_name, price, start_date, end_date, created_at, updated_at`,
		sub.ServiceName,
		sub.Price,
		startDatePtr,
		ID,
	).Scan(
		&newSub.ID,
		&newSub.UserID,
		&newSub.ServiceName,
		&newSub.Price,
		&dbStartDate,
		&endDate,
		&newSub.CreatedAt,
		&newSub.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if !dbStartDate.IsZero() {
		sdt := dbStartDate.Format("2006-01-02")
		newSub.StartDate = &sdt
	}

	if endDate.Valid {
		edt := endDate.Time.Format("2006-01-02")
		newSub.EndDate = &edt
	}

	return &newSub, nil
}

func (s *Store) GetTotalCostByPeriod(ctx context.Context, filter model.TotalCostFilter) (int64, error) {
	var totalCost int64

	query := `
        SELECT COALESCE(SUM(price), 0)
        FROM subscriptions
        WHERE start_date >= $1
          AND start_date <= $2
    `

	args := []any{filter.StartDate, filter.EndDate}
	argPos := 3
	if filter.UserID != nil && *filter.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argPos)
		args = append(args, *filter.UserID)
		argPos++
	}

	if filter.ServiceName != nil && *filter.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argPos)
		args = append(args, *filter.ServiceName)
		argPos++
	}

	err := s.db.QueryRow(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		return 0, err
	}

	return totalCost, nil
}
