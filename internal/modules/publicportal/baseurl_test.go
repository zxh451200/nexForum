package publicportal

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newBaseURLRequest(host, proto, forwardedHost string, useTLS bool) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "http://placeholder.local/", nil)
	r.Host = host
	if proto != "" {
		r.Header.Set("X-Forwarded-Proto", proto)
	}
	if forwardedHost != "" {
		r.Header.Set("X-Forwarded-Host", forwardedHost)
	}
	if useTLS {
		r.TLS = &tls.ConnectionState{}
	}
	return r
}

func TestRequestBaseURL(t *testing.T) {
	t.Setenv(PublicBaseURLEnv, "")
	cases := []struct {
		name          string
		host          string
		proto         string
		forwardedHost string
		useTLS        bool
		want          string
	}{
		{name: "plain host", host: "forum.example.com", want: "http://forum.example.com"},
		{name: "host with port", host: "forum.example.com:8443", want: "http://forum.example.com:8443"},
		{name: "forwarded proto wins", host: "internal:8080", proto: "https", forwardedHost: "forum.example.com", want: "https://forum.example.com"},
		{name: "forwarded proto is whitelisted", host: "forum.example.com", proto: "ftp", want: "http://forum.example.com"},
		{name: "forwarded proto first value", host: "forum.example.com", proto: "https, http", want: "https://forum.example.com"},
		{name: "forwarded host first value", host: "internal:8080", forwardedHost: "forum.example.com, evil.example.com", want: "http://forum.example.com"},
		{name: "tls fallback", host: "forum.example.com", useTLS: true, want: "https://forum.example.com"},
		{name: "crlf host rejected", host: "evil.example.com\r\nSet-Cookie: x=1", want: "http://localhost"},
		{name: "crlf forwarded host falls back", host: "forum.example.com", forwardedHost: "evil.example.com\nX: y", want: "http://forum.example.com"},
		{name: "slash in host rejected", host: "forum.example.com/path", want: "http://localhost"},
		{name: "at sign rejected", host: "evil.example.com@attacker.test", want: "http://localhost"},
		{name: "ipv6 literal rejected", host: "[::1]:8080", want: "http://localhost"},
		{name: "empty host", host: "", want: "http://localhost"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := requestBaseURL(newBaseURLRequest(tc.host, tc.proto, tc.forwardedHost, tc.useTLS))
			if got != tc.want {
				t.Fatalf("requestBaseURL() = %q, want %q", got, tc.want)
			}
			if containsCRLF(got) {
				t.Fatalf("base URL contains CRLF: %q", got)
			}
		})
	}
}

func TestRequestBaseURLEnvOverride(t *testing.T) {
	t.Setenv(PublicBaseURLEnv, "https://public.example.com/")
	got := requestBaseURL(newBaseURLRequest("internal:8080", "http", "", false))
	if got != "https://public.example.com" {
		t.Fatalf("env override = %q", got)
	}
}

func TestRequestBaseURLRejectsBadEnv(t *testing.T) {
	t.Setenv(PublicBaseURLEnv, "javascript:alert(1)")
	got := requestBaseURL(newBaseURLRequest("forum.example.com", "https", "", false))
	if got != "https://forum.example.com" {
		t.Fatalf("bad env should fall back, got %q", got)
	}
}

func TestRequestBaseURLRejectsCRLFEnv(t *testing.T) {
	t.Setenv(PublicBaseURLEnv, "https://forum.example.com\r\nX-Injected: 1")
	got := requestBaseURL(newBaseURLRequest("forum.example.com", "", "", false))
	if got != "http://forum.example.com" || containsCRLF(got) {
		t.Fatalf("crlf env should be ignored, got %q", got)
	}
}

func TestPublicURL(t *testing.T) {
	base := "https://forum.example.com"
	got := publicURL(base, "/t/42", nil)
	if got != "https://forum.example.com/t/42" {
		t.Fatalf("publicURL = %q", got)
	}
	got = publicURL(base, "/wiki/hello-world", nil)
	if got != "https://forum.example.com/wiki/hello-world" {
		t.Fatalf("publicURL wiki = %q", got)
	}
}

func containsCRLF(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' || s[i] == '\n' {
			return true
		}
	}
	return false
}
