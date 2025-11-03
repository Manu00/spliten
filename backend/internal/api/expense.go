package api

import (
	"net/http"
	"time"

	"spliten/internal/models"
	"spliten/internal/db"

	"github.com/gin-gonic/gin"
)

type ExpenseReq struct {
	Description    string   `json:"description"`
	AmountCents    int64    `json:"amount_cents" binding:"required"`
	PaidByID       uint     `json:"paid_by_id" binding:"required"`
	ParticipantIDs []uint   `json:"participant_ids" binding:"required"`
	Date           *string  `json:"date"`
}

func RegisterExpenseRoutes(r *gin.RouterGroup) {
	r.GET("/expenses", getExpenses)
	r.POST("/expenses", addExpense)
}

func getExpenses(c *gin.Context) {
	var expenses []models.Expense
	db.DB.Preload("PaidBy").Preload("Participants").Order("date desc").Find(&expenses)
	c.JSON(http.StatusOK, expenses)
}

func addExpense(c *gin.Context) {
	var req ExpenseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var participants []models.Person
	if err := db.DB.Where("id IN ?", req.ParticipantIDs).Find(&participants).Error; err != nil {
		c.JSON(400, gin.H{"error": "participants not found"})
		return
	}

	e := models.Expense{
		Description:  req.Description,
		AmountCents:  req.AmountCents,
		PaidByID:     req.PaidByID,
		Participants: participants,
	}
	if req.Date != nil {
		t, _ := time.Parse(time.RFC3339, *req.Date)
		e.Date = t
	} else {
		e.Date = time.Now()
	}

	db.DB.Create(&e)
	db.DB.Preload("PaidBy").Preload("Participants").First(&e, e.ID)
	c.JSON(http.StatusCreated, e)
}
