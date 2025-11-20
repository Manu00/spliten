package api

import (
	"net/http"
	"time"

	"spliten/internal/db"
	"spliten/internal/models"

	"github.com/gin-gonic/gin"
)

func RegisterGroupRoutes(r *gin.RouterGroup) {
	r.GET("/groups", getGroups)
	r.POST("/groups", createGroup)
	r.GET("/groups/:id", getGroup)
	r.PUT("/groups/:id", updateGroup)
	r.DELETE("/groups/:id", deleteGroup)
	r.GET("/groups/:id/cycles", getGroupCycles)
	r.GET("/groups/:id/cycles/:cycle_id/summary", getGroupCycleSummary)
	r.POST("/groups/:id/cycles/settle", settleCycle)
}

// Group cycle summary handler
func getGroupCycleSummary(c *gin.Context) {
	groupID := c.Param("id")
	cycleID := c.Param("cycle_id")

	var cycle models.GroupCycle
	if err := db.DB.First(&cycle, cycleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "cycle not found"})
		return
	}

	var group models.ExpenseGroup
	if err := db.DB.Preload("Members").First(&group, groupID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}

	// Get all expenses for this cycle
	var expenses []models.Expense
	if err := db.DB.Preload("PaidBy").Where("group_id = ? AND date BETWEEN ? AND ?",
		groupID, cycle.StartDate, cycle.EndDate).
		Find(&expenses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch expenses"})
		return
	}

	// Calculate total spent by each person
	memberSpent := make(map[uint]int64)
	var totalSpent int64 = 0

	for _, expense := range expenses {
		memberSpent[expense.PaidByID] += expense.AmountCents
		totalSpent += expense.AmountCents
	}

	// Calculate fair share per person
	memberCount := int64(len(group.Members))
	fairShare := int64(0)
	if memberCount > 0 {
		fairShare = totalSpent / memberCount
	}

	// Calculate balances
	var balances []gin.H
	for _, member := range group.Members {
		spent := memberSpent[member.ID]
		balance := spent - fairShare
		balances = append(balances, gin.H{
			"member_id": member.ID,
			"name":      member.Name,
			"spent":     spent,
			"balance":   balance,
		})
	}

	// Build expense summaries
	var expenseList []gin.H
	for _, ex := range expenses {
		paidByName := ""
		if ex.PaidBy.ID != 0 {
			paidByName = ex.PaidBy.Name
		}
		expenseList = append(expenseList, gin.H{
			"id":           ex.ID,
			"description":  ex.Description,
			"amount_cents": ex.AmountCents,
			"paid_by_id":   ex.PaidByID,
			"paid_by_name": paidByName,
			"date":         ex.Date,
			"category_id":  ex.CategoryID,
			"group_id":     ex.GroupID,
		})
	}

	isOverdue := cycle.EndDate.Before(time.Now()) && !cycle.IsSettled

	c.JSON(http.StatusOK, gin.H{
		"cycle": gin.H{
			"id":         cycle.ID,
			"start_date": cycle.StartDate,
			"end_date":   cycle.EndDate,
			"is_settled": cycle.IsSettled,
			"settled_at": cycle.SettledAt,
			"is_overdue": isOverdue,
		},
		"total_spent": totalSpent,
		"fair_share":  fairShare,
		"balances":    balances,
		"expenses":    expenseList,
	})
}

type GroupReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	CycleType   string `json:"cycle_type" binding:"required"`
	StartDate   string `json:"start_date" binding:"required"`
	MemberIDs   []uint `json:"member_ids" binding:"required"`
	AutoSettle  bool   `json:"auto_settle"`
}

func getGroups(c *gin.Context) {
	var groups []models.ExpenseGroup
	db.DB.Preload("Members").Find(&groups)
	c.JSON(http.StatusOK, groups)
}

func createGroup(c *gin.Context) {
	var req GroupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	if req.CycleType != "monthly" && req.CycleType != "weekly" && req.CycleType != "biweekly" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cycle type"})
		return
	}

	var members []models.Person
	if err := db.DB.Where("id IN ?", req.MemberIDs).Find(&members).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member ids"})
		return
	}

	group := models.ExpenseGroup{
		Name:        req.Name,
		Description: req.Description,
		CycleType:   req.CycleType,
		StartDate:   startDate,
		AutoSettle:  req.AutoSettle,
		Members:     members,
	}

	if err := db.DB.Create(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create group"})
		return
	}

	// Create first cycle
	endDate := calculateCycleEndDate(startDate, req.CycleType)
	cycle := models.GroupCycle{
		GroupID:   group.ID,
		StartDate: startDate,
		EndDate:   endDate,
		IsSettled: false,
	}

	if err := db.DB.Create(&cycle).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create cycle"})
		return
	}

	db.DB.Preload("Members").First(&group, group.ID)
	c.JSON(http.StatusCreated, group)
}

func getGroup(c *gin.Context) {
	id := c.Param("id")
	var group models.ExpenseGroup
	if err := db.DB.Preload("Members").First(&group, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	c.JSON(http.StatusOK, group)
}

func updateGroup(c *gin.Context) {
	id := c.Param("id")
	var req GroupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var group models.ExpenseGroup
	if err := db.DB.First(&group, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	var members []models.Person
	if err := db.DB.Where("id IN ?", req.MemberIDs).Find(&members).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member ids"})
		return
	}

	group.Name = req.Name
	group.Description = req.Description
	group.CycleType = req.CycleType
	group.StartDate = startDate
	group.AutoSettle = req.AutoSettle
	group.Members = members

	if err := db.DB.Save(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update group"})
		return
	}

	db.DB.Preload("Members").First(&group, group.ID)
	c.JSON(http.StatusOK, group)
}

func deleteGroup(c *gin.Context) {
	id := c.Param("id")
	var group models.ExpenseGroup
	if err := db.DB.First(&group, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}

	if err := db.DB.Delete(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete group"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "group deleted"})
}

func getGroupCycles(c *gin.Context) {
	id := c.Param("id")
	var cycles []models.GroupCycle
	if err := db.DB.Where("group_id = ?", id).
		Preload("SettledBy").
		Order("start_date desc").
		Find(&cycles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch cycles"})
		return
	}

	// Add computed 'is_overdue' flag for cycles past end date but not settled
	now := time.Now()
	var out []gin.H
	for _, cyc := range cycles {
		isOverdue := cyc.EndDate.Before(now) && !cyc.IsSettled
		out = append(out, gin.H{
			"id":         cyc.ID,
			"group_id":   cyc.GroupID,
			"start_date": cyc.StartDate,
			"end_date":   cyc.EndDate,
			"is_settled": cyc.IsSettled,
			"settled_at": cyc.SettledAt,
			"is_overdue": isOverdue,
		})
	}
	c.JSON(http.StatusOK, out)
}

type SettleCycleReq struct {
	CycleID uint `json:"cycle_id" binding:"required"`
}

func settleCycle(c *gin.Context) {
	var req SettleCycleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var cycle models.GroupCycle
	if err := db.DB.First(&cycle, req.CycleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "cycle not found"})
		return
	}

	// Ensure group is loaded for cycle type
	var group models.ExpenseGroup
	if err := db.DB.First(&group, cycle.GroupID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load group for cycle"})
		return
	}

	if cycle.IsSettled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cycle already settled"})
		return
	}

	now := time.Now()
	cycle.IsSettled = true
	cycle.SettledAt = &now
	// TODO: Add settled_by_id from authenticated user when auth is implemented

	if err := db.DB.Save(&cycle).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to settle cycle"})
		return
	}

	// Create next cycle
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

	c.JSON(http.StatusOK, cycle)
}

func calculateCycleEndDate(start time.Time, cycleType string) time.Time {
	switch cycleType {
	case "weekly":
		return start.AddDate(0, 0, 6)
	case "biweekly":
		return start.AddDate(0, 0, 13)
	case "monthly":
		return start.AddDate(0, 1, -1)
	default:
		return start.AddDate(0, 1, -1)
	}
}
