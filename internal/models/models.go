package models

import "time"

// Subscription represents a subscription record.
type Subscription struct {
	ID          int       `db:"id" json:"id"`
	ServiceName string    `db:"service_name" json:"service_name"`
	Price       int       `db:"price" json:"price"` // целые рубли
	UserID      string    `db:"user_id" json:"user_id"`
	StartMonth  int       `db:"start_month" json:"start_month"`
	StartYear   int       `db:"start_year" json:"start_year"`
	EndMonth    *int      `db:"end_month" json:"end_month,omitempty"`
	EndYear     *int      `db:"end_year" json:"end_year,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
