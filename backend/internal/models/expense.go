package models

import "time"

type Expense struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Description  string    `json:"description"`
	AmountCents  int64     `json:"amount_cents"`
	PaidByID     uint      `json:"paid_by_id"`
	PaidBy       Person    `json:"paid_by" gorm:"foreignKey:PaidByID"`
	Date         time.Time `json:"date"`
	Participants []Person  `json:"participants" gorm:"many2many:expense_participants;"`
	CreatedAt    time.Time `json:"created_at"`
}
