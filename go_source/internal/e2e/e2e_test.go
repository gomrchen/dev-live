package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go_source/router"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const base = "http://127.0.0.1:18089/api/v1"

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gfe2e")
	if err != nil {
		panic(err)
	}
	link := "sqlite::@file(" + filepath.Join(dir, "e.db") + ")"
	if err := gdb.SetConfig(gdb.Config{"default": gdb.ConfigGroup{
		gdb.ConfigNode{Type: "sqlite", Link: link},
	}}); err != nil {
		panic(err)
	}
	ctx := context.Background()
	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS gift (id INTEGER PRIMARY KEY AUTOINCREMENT, gift_id INTEGER, name TEXT, icon TEXT, price INTEGER, type INTEGER, status INTEGER)`,
		`CREATE TABLE IF NOT EXISTS audit_log (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, role TEXT, ip TEXT, method TEXT, path TEXT, status_code INTEGER, created_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS sys_config (id INTEGER PRIMARY KEY AUTOINCREMENT, config_key TEXT, config_value TEXT, remark TEXT, created_at DATETIME, updated_at DATETIME)`,
	} {
		if _, err := g.DB().Exec(ctx, ddl); err != nil {
			panic(err)
		}
	}

	os.Setenv("ADMIN_USERNAME", "admin")
	os.Setenv("ADMIN_PASSWORD", "admin123")

	s := g.Server("e2e")
	s.SetPort(18089)
	s.SetDumpRouterMap(false)
	router.Register(s)
	s.Start()
	waitHealthy()

	code := m.Run()
	s.Shutdown()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func waitHealthy() {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get("http://127.0.0.1:18089/healthz"); err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	panic("server did not become healthy")
}

func doJSON(t *testing.T, method, url string, body any, token string) map[string]any {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, rdr)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func adminLogin(t *testing.T) string {
	out := doJSON(t, "POST", base+"/admin/login", map[string]string{"username": "admin", "password": "admin123"}, "")
	if int(out["code"].(float64)) != 0 {
		t.Fatalf("login failed: %v", out)
	}
	return out["data"].(map[string]any)["token"].(string)
}

func TestAdminGiftHTTPFlow(t *testing.T) {
	token := adminLogin(t)

	// 未授权访问应 401
	if out := doJSON(t, "GET", base+"/admin/gifts", nil, ""); int(out["code"].(float64)) != 401 {
		t.Fatalf("expected 401 without token, got %v", out)
	}

	// 创建礼物
	if out := doJSON(t, "POST", base+"/admin/gifts", map[string]any{"gift_id": 101, "name": "火箭", "price": 100, "type": 2}, token); int(out["code"].(float64)) != 0 {
		t.Fatalf("create gift failed: %v", out)
	}

	// 列表应包含
	list := doJSON(t, "GET", base+"/admin/gifts?page=1&size=10", nil, token)
	data := list["data"].(map[string]any)
	if int(data["total"].(float64)) < 1 {
		t.Fatalf("gift list total < 1: %v", data)
	}

	// 上下架
	if out := doJSON(t, "PUT", base+"/admin/gifts/101/status", map[string]any{"status": 2}, token); int(out["code"].(float64)) != 0 {
		t.Fatalf("set status failed: %v", out)
	}

	// 审计应落库（POST 写操作触发中间件）
	audit := doJSON(t, "GET", base+"/admin/audit-logs?page=1&size=10", nil, token)
	adata := audit["data"].(map[string]any)
	if int(adata["total"].(float64)) < 1 {
		t.Fatalf("audit log not recorded: %v", adata)
	}
}
