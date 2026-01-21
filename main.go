package main

import (
	"gin-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// đăng ký routes
	routes.RegisterApiRoutes(r)

	// chạy server
	r.Run(":8080")
}
