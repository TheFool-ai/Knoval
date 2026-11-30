package http

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"knova/backend/infra/logging"
	"knova/backend/modules/workspace/api"
)

func NewRouter(workspaces api.Service, logger *slog.Logger) *gin.Engine {
	router := gin.New()
	// Establish request context before logging and capture recovered statuses in the request log.
	router.Use(requestID, traceContext, requestLogging(logger), recovery(logger))
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	handler := workspaceHandler{service: workspaces, logger: logger}
	group := router.Group("/api/v1/workspaces")
	group.POST("", handler.create)
	group.GET("", handler.list)
	group.GET("/:workspace_id", handler.get)
	group.PATCH("/:workspace_id", handler.rename)
	group.PATCH("/:workspace_id/profile", handler.updateProfile)
	group.POST("/:workspace_id/archive", handler.archive)
	group.POST("/:workspace_id/restore", handler.restore)
	return router
}

func requestID(c *gin.Context) {
	id := c.GetHeader("X-Request-ID")
	if !validRequestID(id) {
		var value [16]byte
		if _, err := rand.Read(value[:]); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			return
		}
		id = hex.EncodeToString(value[:])
	}
	c.Header("X-Request-ID", id)
	c.Next()
}

func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, char := range id {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.", char) {
			return false
		}
	}
	return true
}

func traceContext(c *gin.Context) {
	trace := logging.TraceContext{RequestID: c.Writer.Header().Get("X-Request-ID")}
	header := c.GetHeader("Traceparent")
	if len(header) == 55 && header[:3] == "00-" && header[35] == '-' && header[52] == '-' {
		traceID, spanID, flags := header[3:35], header[36:52], header[53:]
		if validHex(traceID) && validHex(spanID) && validHex(flags) &&
			traceID != "00000000000000000000000000000000" && spanID != "0000000000000000" {
			trace.TraceID, trace.SpanID = traceID, spanID
		}
	}
	ctx := logging.WithTraceContext(c.Request.Context(), trace)
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

func validHex(value string) bool {
	for _, char := range value {
		if !strings.ContainsRune("0123456789abcdef", char) {
			return false
		}
	}
	return true
}

func requestLogging(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.InfoContext(c.Request.Context(), "HTTP request", "method", c.Request.Method,
			"route", c.FullPath(), "status", c.Writer.Status(), "duration", time.Since(start))
	}
}

func recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.ErrorContext(c.Request.Context(), "HTTP handler panicked", "stack", string(debug.Stack()))
				if c.Writer.Written() {
					c.Abort()
					return
				}
				c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			}
		}()
		c.Next()
	}
}
