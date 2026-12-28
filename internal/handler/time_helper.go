package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

func parseOptionalTimeRange(c *gin.Context) (*time.Time, *time.Time) {
	var start, end *time.Time
	if raw := c.Query("start_time"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			start = &parsed
		}
	}
	if raw := c.Query("end_time"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			end = &parsed
		}
	}
	return start, end
}
