package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type Health struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

//func HealthCheck(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodGet {
//		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
//		return
//	}
//
//	response := Health{
//		Status:  "success",
//		Message: "Expense Tracker API is Running",
//	}
//	w.Header().Set("Content-Type", "application/json")
//	w.WriteHeader(http.StatusOK)
//
//	if err := json.NewEncoder(w).Encode(response); err != nil {
//		return
//	}
//}

func HealthCheck(c *gin.Context) {
	response := Health{
		Status:  "success",
		Message: "Expense Tracker API is Running",
	}

	c.JSON(http.StatusOK, response)
}

func ReadinessCheck(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, Health{
				Status:  "error",
				Message: "Database unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, Health{
			Status:  "success",
			Message: "Application and database are ready",
		})
	}
}
