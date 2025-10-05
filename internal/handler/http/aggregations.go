package handler

import (
	"IndigoTestProject/internal/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
	"time"
)

func (h *Handler) GetAggregations(c *gin.Context) {
	var req model.AggregationsRequest

	idStr := c.Query("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}
	req.PacketID = id

	parseDate := func(param string) (time.Time, error) {
		val := c.Query(param)
		if val == "" {
			return time.Time{}, fmt.Errorf("%s is required", param)
		}

		t, err := time.Parse("2006-01-02", val)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid %s format, expected YYYY-MM-DD", param)
		}

		return t, nil
	}

	if req.From, err = parseDate("from"); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.To, err = parseDate("to"); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := h.srv.GetAggregations(c, &req)
	if err != nil {
		slog.ErrorContext(c, "failed to get aggregations", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get aggregations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   data,
	})
}
