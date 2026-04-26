package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateSubscriptionRequest struct {
	UserID      string `json:"user_id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	UserID      string `json:"user_id,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	Price       int    `json:"price,omitempty"`
	StartDate   string `json:"start_date,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
}

type GetTotalCostRequest struct {
	UserID      *string `json:"user_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
}

type DeleteSubscriptionResponse struct {
	Data string `json:"data"`
}

type TotalCostFilter struct {
	UserID      *string
	ServiceName *string
	StartDate   time.Time
	EndDate     time.Time
}

type Sub struct {
	ID          *uuid.UUID `db:"id" json:"id"`
	ServiceName *string    `db:"service_name" json:"service_name"`
	Price       *int       `db:"price" json:"price"`
	UserID      *uuid.UUID `db:"user_id" json:"user_id"`
	StartDate   *string    `db:"start_date" json:"start_date"`
	EndDate     *string    `db:"end_date" json:"end_date"`
	CreatedAt   *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at" json:"updated_at"`
}
