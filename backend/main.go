package main

import (
	"log"

	"spliten/internal/api"
	"spliten/internal/db"
	"spliten/internal/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()
	db.DB.AutoMigrate(&models.Person{}, &models.Expense{})

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST"},
		AllowHeaders: []string{"Content-Type"},
	}))

	apiGroup := r.Group("/api")
	api.RegisterPeopleRoutes(apiGroup)
	api.RegisterExpenseRoutes(apiGroup)
	api.RegisterSummaryRoutes(apiGroup)

	log.Println("Backend running on :8080")
	r.Run(":8080")
}
