// 集成测试：需 MySQL 运行，执行 go test ./tests/... -v
// 若跳过数据库，可执行 go test ./... -short 仅跑单元测试

package tests

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"planflow/config"
	"planflow/internal/middleware"
	"planflow/modules/auth"
	"planflow/modules/completed"
	"planflow/modules/expectation"
	"planflow/modules/job"
	"planflow/modules/task"
	"planflow/modules/user"

	"github.com/kataras/iris/v12"
)

func TestHealth(t *testing.T) {
	app := iris.New()
	app.Use(middleware.Recovery())
	app.Get("/health", func(ctx iris.Context) {
		ctx.JSON(iris.Map{"status": "ok"})
	})
	app.Build()

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("health want 200 got %d body=%s", rec.Code, rec.Body.String())
	}
	var m map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&m)
	if m["status"] != "ok" {
		t.Error("health should return status ok")
	}
}

func TestLoginAndAPI(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode, skip integration")
	}
	if os.Getenv("DB_HOST") == "" && os.Getenv("CI") == "" {
		t.Skip("DB not configured, skip (set DB_HOST or CI to run)")
	}
	config.InitConfig()
	config.InitDB()
	defer config.CloseDB()

	config.DB.AutoMigrate(&user.User{}, &expectation.Expectation{}, &task.Task{}, &completed.CompletedTask{}, &job.Job{})
	var count int64
	config.DB.Model(&user.User{}).Where("email = ?", "admin@workbench.local").Count(&count)
	if count == 0 {
		hashed, _ := user.HashPassword("Admin123")
		config.DB.Create(&user.User{Name: "管理员", Email: "admin@workbench.local", Password: hashed, Status: 1})
	}

	app := iris.New()
	app.Use(middleware.Recovery())
	app.Use(middleware.CORS())
	app.Get("/health", func(ctx iris.Context) { ctx.JSON(iris.Map{"status": "ok"}) })
	api := app.Party("/api/v1")
	auth.RegisterRoutes(api.Party("/auth"))
	expectation.RegisterRoutes(api)
	task.RegisterRoutes(api)
	completed.RegisterRoutes(api)
	job.RegisterInternalRoutes(api)
	app.Build()

	// Login
	body := []byte(`{"email":"admin@workbench.local","password":"Admin123"}`)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("login want 200 got %d body=%s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&loginResp)
	token := loginResp.Data.Token
	if token == "" {
		t.Fatal("login should return token")
	}

	// Expectations list
	req2 := httptest.NewRequest("GET", "/api/v1/expectations?page=1&page_size=5", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, req2)
	if rec2.Code != 200 {
		t.Errorf("expectations want 200 got %d", rec2.Code)
	}
}
