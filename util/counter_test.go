package util

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestCountRequests ทดสอบว่า middleware นับทุก path (รวม 404) แต่ข้าม path ที่สั่งให้ข้าม
func TestCountRequests(t *testing.T) {
	app := fiber.New()
	app.Use(CountRequests("/livez"))
	app.Get("/", func(c fiber.Ctx) error { return c.SendString("home") })
	app.Get("/user", func(c fiber.Ctx) error { return c.SendString("user") })
	app.Get("/livez", func(c fiber.Ctx) error { return c.SendString("ok") })

	before := GetTotalRequests()

	for _, path := range []string{"/", "/user", "/livez", "/not-found"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
	}

	if diff := GetTotalRequests() - before; diff != 3 {
		t.Errorf("นับได้ %d ครั้ง, ต้องการ 3 ครั้ง (ไม่นับ /livez)", diff)
	}
}