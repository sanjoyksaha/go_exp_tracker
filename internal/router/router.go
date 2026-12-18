package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/handler"
)

func Setup() *gin.Engine {
	r := gin.Default()
	r.GET("/healthcheck", handler.HealthCheck)

	return r
}
