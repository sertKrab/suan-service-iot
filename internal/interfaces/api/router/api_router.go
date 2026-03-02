package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIRouter struct {
	// Add HTTP handlers here later if needed
}

func NewAPIRouter() *APIRouter {
	return &APIRouter{}
}

func (r *APIRouter) SetupRoutes(app *gin.Engine) {
	api := app.Group("/api/v1")

	api.GET("/telemetry/:batch_id", r.getTelemetry)
}

func (r *APIRouter) getTelemetry(c *gin.Context) {
	batchID := c.Param("batch_id")

	// For MVP, we return a mock response.
	c.JSON(http.StatusOK, gin.H{
		"message":  "Telemetry API is ready",
		"batch_id": batchID,
		"status":   "Success",
		"note":     "Data query from InfluxQL via Clean Architecture will be implemented here",
	})
}
