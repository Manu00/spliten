package models

import "time"

type ExpenseGroup struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CycleType   string    `json:"cycle_type"` // "monthly", "weekly", "biweekly"
	StartDate   time.Time `json:"start_date"`
	AutoSettle  bool      `json:"auto_settle"`
	Members     []Person  `json:"members" gorm:"many2many:group_members;"`
	CreatedAt   time.Time `json:"created_at"`
}

type GroupCycle struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	GroupID     uint         `json:"group_id"`
	Group       ExpenseGroup `json:"group"`
	StartDate   time.Time    `json:"start_date"`
	EndDate     time.Time    `json:"end_date"`
	IsSettled   bool         `json:"is_settled"`
	SettledAt   *time.Time   `json:"settled_at"`
	SettledByID *uint        `json:"settled_by_id"`
	SettledBy   *Person      `json:"settled_by" gorm:"foreignKey:SettledByID"`
	CreatedAt   time.Time    `json:"created_at"`
}
