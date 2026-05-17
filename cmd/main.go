package main

import (
	"albumapi/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	routes.RegisterRoutes(router)
	router.Run("localhost:6000")
}
