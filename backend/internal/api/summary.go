package api

import (
	"net/http"
	"time"

	"spliten/internal/db"
	"spliten/internal/models"

	"github.com/gin-gonic/gin"
)

func RegisterSummaryRoutes(r *gin.RouterGroup) {
	r.GET("/summary", getSummary)
}

type Balance struct {
	PersonID  uint   `json:"person_id"`
	Name      string `json:"name"`
	NetCents  int64  `json:"net_cents"`
}
type Transfer struct {
	FromID       uint  `json:"from_id"`
	ToID         uint  `json:"to_id"`
	AmountCents  int64 `json:"amount_cents"`
}

func getSummary(c *gin.Context) {
	cycle := c.Query("cycle")
	fromStr := c.Query("from")
	toStr := c.Query("to")

	now := time.Now()
	var from, to time.Time

	switch {
	case fromStr != "" && toStr != "":
		from, _ = time.Parse("2006-01-02", fromStr)
		to, _ = time.Parse("2006-01-02", toStr)
		to = to.Add(24*time.Hour - time.Nanosecond)
	case cycle == "weekly":
		offset := (int(now.Weekday()) + 6) % 7
		from = now.AddDate(0, 0, -offset)
		to = from.AddDate(0, 0, 7)
	case cycle == "biweekly":
		offset := (int(now.Weekday()) + 6) % 7
		from = now.AddDate(0, 0, -offset)
		_, week := from.ISOWeek()
		if week%2 == 0 {
			from = from.AddDate(0, 0, -7)
		}
		to = from.AddDate(0, 0, 14)
	default:
		year, month, _ := now.Date()
		from = time.Date(year, month, 1, 0, 0, 0, 0, now.Location())
		to = from.AddDate(0, 1, 0)
	}

	var expenses []models.Expense
	db.DB.Preload("PaidBy").Preload("Participants").
		Where("date BETWEEN ? AND ?", from, to).
		Find(&expenses)

	net := map[uint]int64{}
	var people []models.Person
	db.DB.Find(&people)
	for _, p := range people {
		net[p.ID] = 0
	}

	for _, e := range expenses {
		n := int64(len(e.Participants))
		if n == 0 { continue }
		share := e.AmountCents / n
		for _, pt := range e.Participants {
			if pt.ID == e.PaidByID {
				net[pt.ID] += e.AmountCents - share
			} else {
				net[pt.ID] -= share
			}
		}
	}

	// build balances
	var balances []Balance
	for _, p := range people {
		balances = append(balances, Balance{PersonID: p.ID, Name: p.Name, NetCents: net[p.ID]})
	}

	c.JSON(http.StatusOK, gin.H{
		"from": from.Format("2006-01-02"),
		"to":   to.Format("2006-01-02"),
		"balances": balances,
	})
}
