package api

import (
	"net/http"
	"spliten/internal/db"
	"spliten/internal/models"

	"github.com/gin-gonic/gin"
)

func RegisterPeopleRoutes(r *gin.RouterGroup) {
	r.GET("/people", getPeople)
	r.POST("/people", addPerson)
}

func getPeople(c *gin.Context) {
	var people []models.Person
	db.DB.Find(&people)
	c.JSON(http.StatusOK, people)
}

func addPerson(c *gin.Context) {
	var p models.Person
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.DB.Create(&p)
	c.JSON(http.StatusCreated, p)
}
