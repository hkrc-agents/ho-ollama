//go:build harmonyos

package server

import (
	"github.com/gin-gonic/gin"
	"github.com/ollama/ollama/harmonyos/go/admission"
	"log/slog"
	"net/http"
	"os"
)

func harmonyInferenceAdmission() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}
		switch c.Request.URL.Path {
		case "/api/generate", "/api/chat", "/api/embed", "/api/embeddings", "/v1/completions", "/v1/chat/completions", "/v1/embeddings", "/v1/responses", "/v1/messages":
		default:
			c.Next()
			return
		}
		release, err := admission.Acquire(c.Request.Context(), os.Getenv(admission.Environment))
		if err != nil {
			slog.Warn("Harmony inference admission failed", "error", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Inference host cannot confirm foreground execution"})
			return
		}
		defer release()
		c.Next()
	}
}
