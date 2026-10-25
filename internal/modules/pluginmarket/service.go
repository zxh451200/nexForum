package pluginmarket

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"nexforum--git/core/plugin"
	"nexforum--git/core/response"
)

const (
	catalogMaxBytes = 4 << 20
	packageMaxBytes = 64 << 20
)

var versionRe = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+-]{0,31}$`)
var sha256Re = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

type Service struct{ log *zap.Logger }

func NewService(log *zap.Logger) *Service { return &Service{log: log} }

type catalogVersion struct {
	Version          string `json:"version"`
	DownloadURL      string `json:"downloadUrl"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	RequiresNexadmin string `json:"requiresNexadmin"`
	Changelog        string `json:"changelog"`
}

type catalogPlugin struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Summary     string           `json:"summary"`
	Description string           `json:"description"`
	Author      string           `json:"author"`
	License     string           `json:"license"`
	Kind        string           `json:"kind"`
	Homepage    string           `json:"homepage"`
	Versions    []catalogVersion `json:"versions"`
}

type catalogFile struct {
	Version     int             `json:"version"`
	GeneratedAt string          `json:"generatedAt"`
	Plugins     []catalogPlugin `json:"plugins"`
}

// VersionView 是前端可见的版本信息；downloadUrl 只在服务端使用，不下发。
type VersionView struct {
	Version          string `json:"version"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	RequiresNexadmin string `json:"requiresNexadmin,omitempty"`
	Changelog        string `json:"changelog,omitempty"`
}

type PluginView struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Summary          string        `json:"summary,omitempty"`
	Description      string        `json:"description,omitempty"`
	Author           string        `json:"author,omitempty"`
	License          string        `json:"license,omitempty"`
	Kind             string        `json:"kind,omitempty"`
	Homepage         string        `json:"homepage,omitempty"`
	Installed        bool          `json:"installed"`
	InstalledVersion string        `json:"installedVersion,omitempty"`
	LatestVersion    string        `json:"latestVersion"`
	UpgradeAvailable bool          `json:"upgradeAvailable"`
	Versions         []VersionView `json:"versions"`
}

type CatalogView struct {
	Configured bool         `json:"configured"`
	SourceHost string       `json:"sourceHost,omitempty"`
	FetchedAt  string       `json:"fetchedAt,omitempty"`
	Plugins    []PluginView `json:"plugins"`
}

type DownloadResult struct {
	ID             string `json:"id"`
	Version        string `json:"version"`
	Path           string `json:"path"`
	Size           int64  `json:"size"`
	SHA256         string `json:"sha256"`
	InstallCommand string `json:"installCommand"`
	NeedRebuild    bool   `json:"needRebuild"`
}

func catalogURL() string { return strings.TrimSpace(os.Getenv("NEXFORUM_PLUGIN_MARKET_URL")) }

func insecureAllowed() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("NEXFORUM_PLUGIN_MARKET_INSECURE")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func pluginRoot() string {
	if v := strings.TrimSpace(os.Getenv("NEXFORUM_PLUGIN_ROOT")); v != "" {
		return v
	}
	return "."
}

func inboxDir() string {
	if v := strings.TrimSpace(os.Getenv("NEXFORUM_PLUGIN_INBOX")); v != "" {
		return v
	}
	return filepath.Join("data", "plugin-inbox")
}

// Catalog 拉取可信目录并与本地已安装清单合并。
func (s *Service) Catalog(ctx context.Context) (*CatalogView, error) {
	src := catalogURL()
	if src == "" {
		return &CatalogView{Configured: false, Plugins: []PluginView{}}, nil
	}
	u, err := url.Parse(src)
	if err != nil || u.Host == "" {
		return nil, response.BadRequest("error.bad_request").WithMsg("插件市场地址无效，请检查 NEXFORUM_PLUGIN_MARKET_URL")
	}
	raw, err := fetchBytes(ctx, src, catalogMaxBytes)
	if err != nil {
		return nil, response.New(502, "pluginMarket.fetchFailed").WithMsg("插件市场目录拉取失败，请稍后重试")
	}
	var cf catalogFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return nil, response.New(502, "pluginMarket.invalidCatalog").WithMsg("插件市场目录格式无效")
	}
	installed := installedVersions()
	out := &CatalogView{
		Configured: true,
		SourceHost: u.Host,
		FetchedAt:  time.Now().UTC().Format(time.RFC3339),
		Plugins:    make([]PluginView, 0, len(cf.Plugins)),
	}
	seen := map[string]bool{}
	for _, p := range cf.Plugins {
		if !plugin.ValidID(p.ID) || seen[p.ID] {
			s.log.Warn("plugin market: skip invalid or duplicate id", zap.String("id", p.ID))
			continue
		}
		if err := validateVersions(p.Versions); err != nil {
			s.log.Warn("plugin market: skip plugin with bad versions", zap.String("id", p.ID), zap.Error(err))
			continue
		}
		seen[p.ID] = true
		latest := latestVersion(p.Versions)
		view := PluginView{
			ID: p.ID, Name: p.Name, Summary: p.Summary, Description: p.Description,
			Author: p.Author, License: p.License, Kind: p.Kind, Homepage: p.Homepage,
			LatestVersion: latest,
			Versions:      make([]VersionView, 0, len(p.Versions)),
		}
		for _, v := range p.Versions {
			view.Versions = append(view.Versions, VersionView{
				Version: v.Version, SHA256: v.SHA256, Size: v.Size,
				RequiresNexadmin: v.RequiresNexadmin, Changelog: v.Changelog,
			})
		}
		if cur, ok := installed[p.ID]; ok {
			view.Installed = true
			view.InstalledVersion = cur
			view.UpgradeAvailable = compareVersion(cur, latest) < 0
		}
		out.Plugins = append(out.Plugins, view)
	}
	sort.Slice(out.Plugins, func(i, j int) bool { return out.Plugins[i].ID < out.Plugins[j].ID })
	return out, nil
}

// Download 校验目录条目后把插件包下载到 inbox；不会解压，也不会执行包内代码。
func (s *Service) Download(ctx context.Context, userID string, id, version string) (*DownloadResult, error) {
	if !plugin.ValidID(id) {
		return nil, response.BadRequest("error.bad_request").WithMsg("插件 ID 无效")
	}
	if version != "" && !versionRe.MatchString(version) {
		return nil, response.BadRequest("error.bad_request").WithMsg("版本号无效")
	}
	src := catalogURL()
	if src == "" {
		return nil, response.BadRequest("error.bad_request").WithMsg("未配置插件市场目录")
	}
	raw, err := fetchBytes(ctx, src, catalogMaxBytes)
	if err != nil {
		return nil, response.New(502, "pluginMarket.fetchFailed").WithMsg("插件市场目录拉取失败，请稍后重试")
	}
	var cf catalogFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return nil, response.New(502, "pluginMarket.invalidCatalog").WithMsg("插件市场目录格式无效")
	}
	var target *catalogPlugin
	for i := range cf.Plugins {
		if cf.Plugins[i].ID == id {
			target = &cf.Plugins[i]
			break
		}
	}
	if target == nil {
		return nil, response.NotFound("pluginMarket.notFound").WithMsg("目录中没有该插件")
	}
	if err := validateVersions(target.Versions); err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("目录中的版本信息无效")
	}
	want := latestVersion(target.Versions)
	if version != "" {
		want = version
	}
	var entry *catalogVersion
	for i := range target.Versions {
		if target.Versions[i].Version == want {
			entry = &target.Versions[i]
			break
		}
	}
	if entry == nil {
		return nil, response.NotFound("pluginMarket.versionNotFound").WithMsg("目录中没有该版本")
	}

	body, err := fetchBytes(ctx, entry.DownloadURL, packageMaxBytes)
	if err != nil {
		return nil, response.New(502, "pluginMarket.downloadFailed").WithMsg("插件包下载失败，请稍后重试")
	}
	sum := sha256.Sum256(body)
	got := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(strings.ToLower(got)), []byte(strings.ToLower(entry.SHA256))) != 1 {
		return nil, response.BadRequest("pluginMarket.checksumMismatch").WithMsg("插件包校验失败（sha256 不一致），已丢弃")
	}

	dir := inboxDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s-%s.zip", id, want)
	dst := filepath.Join(dir, name)
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return nil, err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return nil, err
	}
	if s.log != nil {
		s.log.Info("plugin market: package downloaded",
			zap.String("plugin", id), zap.String("version", want),
			zap.String("sha256", got), zap.String("user", userID))
	}
	rel := filepath.ToSlash(dst)
	return &DownloadResult{
		ID: id, Version: want, Path: rel, Size: int64(len(body)), SHA256: got,
		InstallCommand: "go run ./cmd/nexadmin plugin install " + shellQuote(rel),
		NeedRebuild:    true,
	}, nil
}

func validateVersions(list []catalogVersion) error {
	if len(list) == 0 {
		return errors.New("empty versions")
	}
	for _, v := range list {
		if !versionRe.MatchString(v.Version) {
			return fmt.Errorf("bad version %q", v.Version)
		}
		if !sha256Re.MatchString(v.SHA256) {
			return fmt.Errorf("version %s: bad sha256", v.Version)
		}
		if err := checkDownloadURL(v.DownloadURL); err != nil {
			return fmt.Errorf("version %s: %w", v.Version, err)
		}
	}
	return nil
}

func checkDownloadURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("downloadUrl 无效")
	}
	if u.User != nil {
		return errors.New("downloadUrl 不能包含凭据")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" && insecureAllowed() {
		return nil
	}
	return errors.New("downloadUrl 必须是 https（本地联调可设置 NEXFORUM_PLUGIN_MARKET_INSECURE=1）")
}

func fetchBytes(ctx context.Context, raw string, limit int64) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && insecureAllowed()) {
		return nil, errors.New("insecure url")
	}
	if !insecureAllowed() {
		if err := ensurePublicHost(ctx, u.Hostname()); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		// 连接前对解析后的真实 IP 复检：先解析再放行会有 DNS rebinding 窗口。
		Control: func(_, address string, _ syscall.RawConn) error {
			if insecureAllowed() {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if blockedIP(net.ParseIP(host)) {
				return fmt.Errorf("blocked address %s", host)
			}
			return nil
		},
	}
	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           dialer.DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
		},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			if err := checkDownloadURL(r.URL.String()); err != nil {
				return err
			}
			// 重定向同样要过私网校验，否则可用 302 绕过首跳的 SSRF 防护。
			if !insecureAllowed() {
				return ensurePublicHost(ctx, r.URL.Hostname())
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("response too large")
	}
	return data, nil
}

var blockedCIDRs = func() []*net.IPNet {
	list := []string{"100.64.0.0/10", "198.18.0.0/15", "0.0.0.0/8", "240.0.0.0/4"}
	out := make([]*net.IPNet, 0, len(list))
	for _, raw := range list {
		_, n, err := net.ParseCIDR(raw)
		if err == nil {
			out = append(out, n)
		}
	}
	return out
}()

func blockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	for _, n := range blockedCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// ensurePublicHost 是做预检；真正的防护在 Dialer.Control 对实际连接 IP 复检（防 DNS rebinding）。
func ensurePublicHost(ctx context.Context, host string) error {
	if host == "" {
		return errors.New("empty host")
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return err
	}
	for _, a := range addrs {
		if blockedIP(a.IP) {
			return fmt.Errorf("blocked host %s", host)
		}
	}
	return nil
}

// shellQuote 让复制出来的安装命令在含空格/特殊字符的路径下仍然安全（POSIX 单引号）。
func shellQuote(s string) string {
	if ok, _ := regexp.MatchString(`^[A-Za-z0-9_./:\-]+$`, s); ok {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func installedVersions() map[string]string {
	out := map[string]string{}
	entries, err := os.ReadDir(filepath.Join(pluginRoot(), "plugins"))
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() || !plugin.ValidID(e.Name()) {
			continue
		}
		m, err := plugin.LoadManifest(filepath.Join(pluginRoot(), "plugins", e.Name()))
		if err != nil {
			continue
		}
		out[m.ID] = m.Version
	}
	return out
}

func latestVersion(list []catalogVersion) string {
	best := list[0].Version
	for _, v := range list[1:] {
		if compareVersion(best, v.Version) < 0 {
			best = v.Version
		}
	}
	return best
}

// compareVersion 逐段比较：缺失段视为 0；同数值段带后缀（如 -beta）低于无后缀。
func compareVersion(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	seg := func(list []string, i int) string {
		if i < len(list) {
			return list[i]
		}
		return "0"
	}
	for i := 0; i < n; i++ {
		x, y := seg(as, i), seg(bs, i)
		xn, xok := leadingInt(x)
		yn, yok := leadingInt(y)
		if xok && yok {
			if xn != yn {
				if xn < yn {
					return -1
				}
				return 1
			}
			xs, ys := x[digitsLen(x):], y[digitsLen(y):]
			switch {
			case xs != "" && ys == "":
				return -1
			case xs == "" && ys != "":
				return 1
			case xs != ys:
				if xs < ys {
					return -1
				}
				return 1
			}
			continue
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func digitsLen(s string) int {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

func leadingInt(s string) (int, bool) {
	n := digitsLen(s)
	if n == 0 {
		return 0, false
	}
	v, err := strconv.Atoi(s[:n])
	return v, err == nil
}
