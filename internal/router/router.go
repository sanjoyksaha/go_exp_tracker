package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/handler"
)

func Setup(db *sqlx.DB) *gin.Engine {
	r := gin.Default()
	r.GET("/healthcheck", handler.HealthCheck)
	r.GET("/ready", handler.ReadinessCheck(db))

	return r
}
