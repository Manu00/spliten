package api

import (
	"net/http"
	"time"

	"spliten/internal/db"
	"spliten/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ParticipantShare struct {
	PersonID   uint `json:"person_id" binding:"required"`
	ShareRatio int  `json:"share_ratio" binding:"required"`
}

type ExpenseReq struct {
	Description  string             `json:"description"`
	AmountCents  int64              `json:"amount_cents" binding:"required"`
	PaidByID     uint               `json:"paid_by_id" binding:"required"`
	Participants []ParticipantShare `json:"participants"`
	CategoryID   *uint              `json:"category_id"`
	GroupID      *uint              `json:"group_id"`
	Date         *string            `json:"date"`
}

func RegisterExpenseRoutes(r *gin.RouterGroup) {
	r.GET("/expenses", getExpenses)
	r.POST("/expenses", addExpense)
	r.PUT("/expenses/:id", editExpense)
	r.DELETE("/expenses/:id", deleteExpense)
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

	e := models.Expense{
		Description: req.Description,
		AmountCents: req.AmountCents,
		PaidByID:    req.PaidByID,
		CategoryID:  req.CategoryID,
		GroupID:     req.GroupID,
	}

	var participantIDs []uint
	participantShares := make(map[uint]int)

	if len(req.Participants) > 0 {
		// Use the new participants with share ratios
		for _, p := range req.Participants {
			participantIDs = append(participantIDs, p.PersonID)
			participantShares[p.PersonID] = p.ShareRatio
		}
	} else {
		c.JSON(400, gin.H{"error": "no participants provided"})
		return
	}

	var participants []models.Person
	if err := db.DB.Where("id IN ?", participantIDs).Find(&participants).Error; err != nil {
		c.JSON(400, gin.H{"error": "participants not found"})
		return
	}
	var expenseDate time.Time
	if req.Date != nil {
		t, _ := time.Parse(time.RFC3339, *req.Date)
		e.Date = t
		expenseDate = t
	} else {
		e.Date = time.Now()
		expenseDate = e.Date
	}

	// If this expense belongs to a group, ensure it is being added to a non-settled cycle.
	if req.GroupID != nil {
		var group models.ExpenseGroup
		if err := db.DB.First(&group, *req.GroupID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "group not found"})
			return
		}

		var cycle models.GroupCycle
		// Try to find the cycle that contains the expense date
		if err := db.DB.Where("group_id = ? AND start_date <= ? AND end_date >= ?", *req.GroupID, expenseDate, expenseDate).First(&cycle).Error; err != nil {
			// If no exact covering cycle, pick the latest cycle
			if err := db.DB.Where("group_id = ?", *req.GroupID).Order("start_date desc").First(&cycle).Error; err != nil {
				// no cycle found, continue (group may not have cycles)
			}
		}

		if cycle.ID != 0 {
			now := time.Now()
			// If AutoSettle is enabled and cycle is past its end date and not settled, auto-settle it
			if group.AutoSettle && cycle.EndDate.Before(now) && !cycle.IsSettled {
				cycle.IsSettled = true
				cycle.SettledAt = &now
				if err := db.DB.Save(&cycle).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to auto-settle cycle"})
					return
				}
				// create next cycle
				nextStart := cycle.EndDate.Add(24 * time.Hour)
				nextEnd := calculateCycleEndDate(nextStart, group.CycleType)
				nextCycle := models.GroupCycle{
					GroupID:   cycle.GroupID,
					StartDate: nextStart,
					EndDate:   nextEnd,
					IsSettled: false,
				}
				if err := db.DB.Create(&nextCycle).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create next cycle"})
					return
				}
				c.JSON(http.StatusBadRequest, gin.H{"error": "cycle was auto-settled; cannot add expense to settled cycle"})
				return
			}

			if cycle.IsSettled {
				c.JSON(http.StatusBadRequest, gin.H{"error": "cannot add expense to settled cycle"})
				return
			}
		}
	}

	// Use a transaction to ensure data consistency
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// Create the expense first
		if err := tx.Create(&e).Error; err != nil {
			return err
		}

		// Create participant details with share ratios
		for _, participant := range participants {
			detail := models.ExpenseParticipant{
				ExpenseID:  e.ID,
				PersonID:   participant.ID,
				ShareRatio: participantShares[participant.ID],
			}
			if err := tx.Create(&detail).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create expense"})
		return
	}

	db.DB.Preload("PaidBy").
		Preload("Participants").
		Preload("Category").
		Preload("Group").
		Preload("ParticipantDetails.Person").
		First(&e, e.ID)
	c.JSON(http.StatusCreated, e)
}

// Edit an expense by ID
func editExpense(c *gin.Context) {
	var req ExpenseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := c.Param("id")
	var expense models.Expense
	if err := db.DB.Preload("Participants").First(&expense, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "expense not found"})
		return
	}

	// Support new participants with share ratios
	var participantIDs []uint
	participantShares := make(map[uint]int)
	if len(req.Participants) > 0 {
		for _, p := range req.Participants {
			participantIDs = append(participantIDs, p.PersonID)
			participantShares[p.PersonID] = p.ShareRatio
		}
	} else {
		c.JSON(400, gin.H{"error": "no participants provided"})
		return
	}

	var participants []models.Person
	if err := db.DB.Where("id IN ?", participantIDs).Find(&participants).Error; err != nil {
		c.JSON(400, gin.H{"error": "participants not found"})
		return
	}

	expense.Description = req.Description
	expense.AmountCents = req.AmountCents
	expense.PaidByID = req.PaidByID
	expense.CategoryID = req.CategoryID
	expense.GroupID = req.GroupID
	if req.Date != nil {
		t, _ := time.Parse(time.RFC3339, *req.Date)
		expense.Date = t
	}

	// Use a transaction to ensure data consistency
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// Update the expense first
		if err := tx.Save(&expense).Error; err != nil {
			return err
		}

		// Remove old participant details
		if err := tx.Where("expense_id = ?", expense.ID).Delete(&models.ExpenseParticipant{}).Error; err != nil {
			return err
		}

		// Add new participant details
		for _, participant := range participants {
			detail := models.ExpenseParticipant{
				ExpenseID:  expense.ID,
				PersonID:   participant.ID,
				ShareRatio: participantShares[participant.ID],
			}
			if err := tx.Create(&detail).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update expense"})
		return
	}

	db.DB.Preload("PaidBy").Preload("Participants").Preload("Category").Preload("Group").Preload("ParticipantDetails.Person").First(&expense, expense.ID)
	c.JSON(http.StatusOK, expense)
}

// Delete an expense by ID
func deleteExpense(c *gin.Context) {
	id := c.Param("id")
	var expense models.Expense
	if err := db.DB.First(&expense, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "expense not found"})
		return
	}

	if err := db.DB.Delete(&expense).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete expense"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "expense deleted"})
}
