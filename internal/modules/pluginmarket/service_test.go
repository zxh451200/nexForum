package pluginmarket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap"

	"nexforum--git/core/plugin"
)

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.2.0", "1.10.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.0", "1.0.0", 0},
		{"1.0.0-beta", "1.0.0", -1},
	}
	for _, c := range cases {
		got := compareVersion(c.a, c.b)
		if (got < 0 && c.want >= 0) || (got > 0 && c.want <= 0) || (got == 0 && c.want != 0) {
			t.Errorf("compareVersion(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestValidateVersionsSecurity(t *testing.T) {
	t.Setenv("NEXFORUM_PLUGIN_MARKET_INSECURE", "0")
	good := catalogVersion{Version: "1.0.0", SHA256: fmt.Sprintf("%064x", 1), DownloadURL: "https://example.com/p.zip"}
	if err := validateVersions([]catalogVersion{good}); err != nil {
		t.Fatalf("good entry rejected: %v", err)
	}
	bad := []catalogVersion{
		{Version: "1.0.0", SHA256: "abc", DownloadURL: "https://example.com/p.zip"},
		{Version: "1.0.0", SHA256: good.SHA256, DownloadURL: "http://example.com/p.zip"},
		{Version: "1.0.0", SHA256: good.SHA256, DownloadURL: "https://user:pass@example.com/p.zip"},
		{Version: "../x", SHA256: good.SHA256, DownloadURL: "https://example.com/p.zip"},
	}
	for i, v := range bad {
		if err := validateVersions([]catalogVersion{v}); err == nil {
			t.Errorf("case %d should be rejected", i)
		}
	}
}

func TestCatalogMergesInstalledAndDownloadVerifiesChecksum(t *testing.T) {
	t.Setenv("NEXFORUM_PLUGIN_MARKET_INSECURE", "1")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "plugins", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := "id: demo\nname: Demo\nversion: 1.0.0\nedition: free\n"
	if err := os.WriteFile(filepath.Join(root, "plugins", "demo", "plugin.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXFORUM_PLUGIN_ROOT", root)
	t.Setenv("NEXFORUM_PLUGIN_INBOX", filepath.Join(root, "inbox"))

	pkg := []byte("PK\x03\x04fake-plugin-package")
	sum := sha256.Sum256(pkg)
	pkgHash := hex.EncodeToString(sum[:])

	mux := http.NewServeMux()
	var base string
	mux.HandleFunc("/pkg.zip", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(pkg)
	})
	mux.HandleFunc("/catalog.json", func(w http.ResponseWriter, r *http.Request) {
		body, _ := json.Marshal(catalogFile{Version: 1, Plugins: []catalogPlugin{
			{ID: "demo", Name: "Demo", License: "MIT", Versions: []catalogVersion{
				{Version: "1.0.0", DownloadURL: base + "/pkg.zip", SHA256: pkgHash, Size: int64(len(pkg))},
				{Version: "1.2.0", DownloadURL: base + "/pkg.zip", SHA256: pkgHash, Size: int64(len(pkg))},
			}},
			{ID: "Bad_ID", Name: "bad", Versions: []catalogVersion{{Version: "1.0.0", DownloadURL: base + "/pkg.zip", SHA256: pkgHash}}},
		}})
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	base = srv.URL
	t.Setenv("NEXFORUM_PLUGIN_MARKET_URL", srv.URL+"/catalog.json")

	if m, err := plugin.LoadManifest(filepath.Join(root, "plugins", "demo")); err != nil {
		t.Fatalf("manifest: %v", err)
	} else {
		t.Logf("manifest parsed: %s %s", m.ID, m.Version)
	}
	svc := NewService(zap.NewNop())
	cat, err := svc.Catalog(context.Background())
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if !cat.Configured || len(cat.Plugins) != 1 {
		t.Fatalf("catalog view = %+v", cat)
	}
	p := cat.Plugins[0]
	if p.ID != "demo" || !p.Installed || p.InstalledVersion != "1.0.0" || p.LatestVersion != "1.2.0" || !p.UpgradeAvailable {
		t.Fatalf("merged view = %+v", p)
	}

	res, err := svc.Download(context.Background(), "1", "demo", "1.2.0")
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if res.SHA256 != pkgHash || !res.NeedRebuild || res.Version != "1.2.0" {
		t.Fatalf("result = %+v", res)
	}
	got, err := os.ReadFile(filepath.Join(root, "inbox", "demo-1.2.0.zip"))
	if err != nil || string(got) != string(pkg) {
		t.Fatalf("inbox file = %q, %v", got, err)
	}

	// 校验和不匹配时必须丢弃，不能落盘
	mux.HandleFunc("/catalog-bad.json", func(w http.ResponseWriter, r *http.Request) {
		body, _ := json.Marshal(catalogFile{Version: 1, Plugins: []catalogPlugin{
			{ID: "other", Name: "Other", Versions: []catalogVersion{
				{Version: "1.0.0", DownloadURL: base + "/pkg.zip", SHA256: fmt.Sprintf("%064x", 9)},
			}},
		}})
		_, _ = w.Write(body)
	})
	t.Setenv("NEXFORUM_PLUGIN_MARKET_URL", srv.URL+"/catalog-bad.json")
	if _, err := svc.Download(context.Background(), "1", "other", "1.0.0"); err == nil {
		t.Fatal("checksum mismatch must fail")
	}
	if _, err := os.Stat(filepath.Join(root, "inbox", "other-1.0.0.zip")); !os.IsNotExist(err) {
		t.Fatal("mismatched package must not be written")
	}
}

func TestEnsurePublicHostBlocksPrivateTargets(t *testing.T) {
	ctx := context.Background()
	for _, host := range []string{"127.0.0.1", "localhost", "10.0.0.1", "192.168.1.10", "::1", "169.254.1.1"} {
		if err := ensurePublicHost(ctx, host); err == nil {
			t.Errorf("host %q must be blocked", host)
		}
	}
}

func TestBlockedIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.9", "192.168.0.1", "169.254.1.1", "100.64.0.1", "198.18.0.1", "0.0.0.0", "::1"} {
		if !blockedIP(net.ParseIP(raw)) {
			t.Errorf("%s must be blocked", raw)
		}
	}
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "114.114.114.114"} {
		if blockedIP(net.ParseIP(raw)) {
			t.Errorf("%s must be allowed", raw)
		}
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("data/plugin-inbox/a-1.0.0.zip"); got != "data/plugin-inbox/a-1.0.0.zip" {
		t.Fatalf("safe path changed: %q", got)
	}
	got := shellQuote("C:\\Program Files\\nex\\a.zip")
	if !strings.HasPrefix(got, "'") || !strings.HasSuffix(got, "'") {
		t.Fatalf("unsafe path not quoted: %q", got)
	}
	if !strings.Contains(shellQuote("a;rm -rf /"), "'") {
		t.Fatal("metacharacters must be quoted")
	}
}
