package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// cors должен отвечать на preflight OPTIONS из Thunderbird (moz-extension://)
// и не отдавать заголовки посторонним origin'ам.
func TestCORSForThunderbirdExtension(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(cors())
	engine.GET("/api/v1/signature", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	preflight := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/signature?email=a@b.c", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "authorization")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	// Preflight плагина: 204 и разрешение на Authorization.
	rec := preflight("moz-extension://ca92de0b-9d51-4f3e-a1bf-51dcde17987b")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight: %d %s", rec.Code, rec.Body.String())
	}
	if got, want := rec.Header().Get("Access-Control-Allow-Origin"), "moz-extension://ca92de0b-9d51-4f3e-a1bf-51dcde17987b"; got != want {
		t.Errorf("allow-origin = %q, want %q", got, want)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Errorf("allow-headers = %q, want Authorization", rec.Header().Get("Access-Control-Allow-Headers"))
	}

	// Обычный GET с origin плагина тоже получает allow-origin.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/signature?email=a@b.c", nil)
	req.Header.Set("Origin", "moz-extension://ca92de0b-9d51-4f3e-a1bf-51dcde17987b")
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Errorf("GET: %d, allow-origin = %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// Посторонний origin — без CORS-заголовков.
	if got := preflight("https://evil.example").Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("чужой origin получил allow-origin = %q", got)
	}
}
