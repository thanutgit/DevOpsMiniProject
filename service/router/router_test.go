package router

import (
	"DevOpsMiniProject/di/config"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestInitRouter(t *testing.T) {
	app := fiber.New()
	cfg := &config.Config{}
	cfg.Server.Env = "test"

	InitRouter(app, nil, cfg)

	for _, path := range []string{"/livez", "/about"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s = %d, ต้องการ 200", path, resp.StatusCode)
		}
	}
}