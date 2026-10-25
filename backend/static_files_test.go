package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func TestEmbeddedPublicFilesAreServed(t *testing.T) {
	app := fiber.New()
	app.Get("/*", static.New("static/public", static.Config{FS: publicFiles}))

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read index response: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if !strings.Contains(strings.ToLower(string(body)), "<html") {
		t.Fatalf("index response does not contain the embedded frontend: %s", body)
	}
}
