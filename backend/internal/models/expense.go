package models

import "time"

type ExpenseParticipant struct {
	ExpenseID uint    `json:"expense_id" gorm:"primaryKey"`
	PersonID  uint    `json:"person_id" gorm:"primaryKey"`
	Person    Person  `json:"person"`
	ShareRatio int    `json:"share_ratio" gorm:"default:100"` // 100 means 1.0, 50 means 0.5, etc.
}

type Expense struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	Description  string       `json:"description"`
	AmountCents  int64       `json:"amount_cents"`
	PaidByID     uint        `json:"paid_by_id"`
	PaidBy       Person      `json:"paid_by" gorm:"foreignKey:PaidByID"`
	CategoryID   *uint       `json:"category_id"`
	Category     *Category   `json:"category" gorm:"foreignKey:CategoryID"`
	GroupID      *uint       `json:"group_id"`
	Group        *ExpenseGroup `json:"group" gorm:"foreignKey:GroupID"`
	Date         time.Time   `json:"date"`
	Participants []Person    `json:"participants" gorm:"many2many:expense_participants;"`
	ParticipantDetails []ExpenseParticipant `json:"participant_details" gorm:"foreignKey:ExpenseID"`
	CreatedAt    time.Time   `json:"created_at"`
}
