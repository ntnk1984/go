package controllers

import (
	"net/http"
	"strconv"

	"gin-postgres-api/config"
	"gin-postgres-api/models"

	"github.com/gin-gonic/gin"
)

// GET /api/ping
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

// GET /api/users/:name
func GetUser(c *gin.Context) {
	name := c.Param("name")

	c.JSON(http.StatusOK, gin.H{
		"user": name,
	})
}

// POST /api/login
func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": req.Username,
		"status":   "login success",
	})
}

func GetUsers(c *gin.Context) {
	rows, err := config.DB.Query(`SELECT id, login FROM res_users`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	users := []models.User{}

	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

// GET /api/users?page=1&pageSize=10
func GetUsersPaging(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("pageSize", "10")

	p, _ := strconv.Atoi(page)
	ps, _ := strconv.Atoi(pageSize)

	offset := (p - 1) * ps

	rows, err := config.DB.Query(
		`SELECT id, login
		 FROM res_users
		 ORDER BY id
		 LIMIT $1 OFFSET $2`,
		ps, offset,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}

	c.JSON(http.StatusOK, gin.H{
		"page":     p,
		"pageSize": ps,
		"data":     users,
	})
}

// POST /api/user
func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(
		`INSERT INTO users(name) VALUES ($1) RETURNING id`,
		user.Name,
	).Scan(&user.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}
