package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
