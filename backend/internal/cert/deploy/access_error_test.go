package deploy

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSafeLineSiteListURLEncodesSiteName(t *testing.T) {
	const siteName = "测试 站点 & 1+1"
	rawURL := safeLineSiteListURL(2, 100, siteName)
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.Query().Get("site"); got != siteName {
		t.Fatalf("site query = %q, want %q", got, siteName)
	}
	if parsed.Query().Get("page") != "2" || parsed.Query().Get("page_size") != "100" {
		t.Fatalf("unexpected pagination query: %s", rawURL)
	}
	if strings.Contains(rawURL, " ") {
		t.Fatalf("URL contains an unescaped space: %s", rawURL)
	}
}

func prepareUnreachableAccess(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "data", "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE access (id INTEGER PRIMARY KEY, name TEXT, type TEXT, config TEXT, create_time TEXT, update_time TEXT);`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO access(id, name, type, config) VALUES (1, 'unreachable', 'safeline', '{"url":"http://127.0.0.1:1","api_token":"test","ignore_ssl":"0"}')`)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(original) })
}

func TestDeploySafeLineWafSiteReportsAPIRequestFailure(t *testing.T) {
	prepareUnreachableAccess(t)
	cfg := map[string]any{
		"provider_id": "1",
		"siteName":    "example-site",
		"certificate": map[string]any{"cert": "test-cert", "key": "test-key"},
	}
	err := DeploySafeLineWafSite(cfg, nil)
	if err == nil {
		t.Fatal("expected an API request error")
	}
	if !strings.Contains(err.Error(), "雷池WAF授权API请求失败") {
		t.Fatalf("error does not identify the API failure: %v", err)
	}
	if strings.Contains(err.Error(), "找不到") {
		t.Fatalf("connection failure was reported as a missing site: %v", err)
	}
}

func TestDeployBtWafSiteReportsAPIRequestFailure(t *testing.T) {
	prepareUnreachableAccess(t)
	cfg := map[string]any{
		"provider_id": "1",
		"siteName":    "example-site",
		"certificate": map[string]any{"cert": "test-cert", "key": "test-key"},
	}
	err := DeployBtWafSite(cfg)
	if err == nil {
		t.Fatal("expected an API request error")
	}
	if !strings.Contains(err.Error(), "宝塔WAF授权API请求失败") {
		t.Fatalf("error does not identify the API failure: %v", err)
	}
	if strings.Contains(err.Error(), "找不到") {
		t.Fatalf("connection failure was reported as a missing site: %v", err)
	}
}
