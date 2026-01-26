// package main

// import (
// 	"gin-postgres-api/routes"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	r := gin.Default()

// 	// đăng ký routes
// 	routes.RegisterApiRoutes(r)

// 	// chạy server
// 	r.Run(":8080")
// }

package main

import (
	"gin-postgres-api/config"
	"gin-postgres-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()
	routes.RegisterApiRoutes(r)

	r.Run(":8080")
}
