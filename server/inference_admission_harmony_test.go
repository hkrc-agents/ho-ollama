//go:build harmonyos

package server

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdmissionRejectsBeforeModelHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("HARMONY_INFERENCE_ADMISSION_DIR", t.TempDir()+"/missing")
	for _, path := range []string{"/api/generate", "/api/chat", "/api/embed", "/v1/chat/completions", "/v1/messages"} {
		t.Run(path, func(t *testing.T) {
			calls := 0
			r := gin.New()
			r.Use(harmonyInferenceAdmission())
			r.POST(path, func(c *gin.Context) { calls++; c.Status(200) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
			if w.Code != 503 || calls != 0 {
				t.Fatalf("unadmitted computation: code=%d calls=%d", w.Code, calls)
			}
		})
	}
}
func TestNonInferenceAndUnmanagedHostsUnchanged(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, env := range []string{"", "/missing"} {
		t.Setenv("HARMONY_INFERENCE_ADMISSION_DIR", env)
		r := gin.New()
		r.Use(harmonyInferenceAdmission())
		r.GET("/api/version", func(c *gin.Context) { c.Status(200) })
		r.POST("/api/create", func(c *gin.Context) { c.Status(200) })
		for _, request := range []*http.Request{httptest.NewRequest("GET", "/api/version", nil), httptest.NewRequest("POST", "/api/create", nil)} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, request)
			if w.Code != 200 {
				t.Fatal(w.Code)
			}
		}
	}
}
