package main

import (
	"r4qq/external-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.DebugMode)
	router := gin.Default()
	router.StaticFile("/", "./static/index.html")
	router.GET("/forecast", handlers.GetForecast)
	router.GET("/forecast/average", handlers.GetAverageTemp)
	router.GET("/posts", handlers.GetPostsAndUsers)
	router.Run("localhost:8000")
}
