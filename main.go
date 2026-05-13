package main

import (
	"r4qq/external-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.DebugMode)
	router := gin.Default()
	router.GET("/forecast", handlers.GetForecast)
	router.Run("localhost:8000")
}
