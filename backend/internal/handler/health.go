package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

type HealthHandler struct {
	db *pgxpool.Pool
}

func NewHealthHandler(db *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		response.Error(
			c,
			http.StatusServiceUnavailable,
			"Database is unavailable",
		)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Health check successful",
		gin.H{
			"database": "connected",
		},
	)
}
