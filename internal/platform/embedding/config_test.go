package embedding

import (
	"strings"
	"testing"
	"time"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"NEXFORUM_EMBEDDING_BASE_URL",
		"NEXFORUM_EMBEDDING_API_KEY",
		"NEXFORUM_EMBEDDING_MODEL",
		"NEXFORUM_EMBEDDING_TIMEOUT_SECONDS",
	} {
		t.Setenv(k, "")
	}
}

func TestFromEnvDefaults(t *testing.T) {
	clearEnv(t)
	cfg := FromEnv()
	if cfg.Model != DefaultModel {
		t.Fatalf("model = %q, want %q", cfg.Model, DefaultModel)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Fatalf("timeout = %v, want %v", cfg.Timeout, DefaultTimeout)
	}
	if cfg.Ready() {
		t.Fatal("empty config must not be ready")
	}
}

func TestFromEnvCustom(t *testing.T) {
	clearEnv(t)
	t.Setenv("NEXFORUM_EMBEDDING_BASE_URL", "https://api.example.com/v1/")
	t.Setenv("NEXFORUM_EMBEDDING_API_KEY", "secret")
	t.Setenv("NEXFORUM_EMBEDDING_MODEL", "bge-m3")
	t.Setenv("NEXFORUM_EMBEDDING_TIMEOUT_SECONDS", "7")
	cfg := FromEnv()
	if cfg.BaseURL != "https://api.example.com/v1/" || cfg.APIKey != "secret" || cfg.Model != "bge-m3" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Timeout != 7*time.Second {
		t.Fatalf("timeout = %v", cfg.Timeout)
	}
	if got := cfg.endpoint(); got != "https://api.example.com/v1/embeddings" {
		t.Fatalf("endpoint = %q", got)
	}
	if !cfg.Ready() {
		t.Fatal("complete remote config must be ready")
	}
}

func TestFromEnvInvalidTimeoutFallsBack(t *testing.T) {
	clearEnv(t)
	t.Setenv("NEXFORUM_EMBEDDING_TIMEOUT_SECONDS", "-3")
	if got := FromEnv().Timeout; got != DefaultTimeout {
		t.Fatalf("timeout = %v, want default", got)
	}
	t.Setenv("NEXFORUM_EMBEDDING_TIMEOUT_SECONDS", "9999")
	if got := FromEnv().Timeout; got != MaxTimeout {
		t.Fatalf("timeout = %v, want %v", got, MaxTimeout)
	}
}

func TestFromSettings(t *testing.T) {
	fallback := Config{Model: ""} // 未显式给模型
	cfg := FromSettings(map[string]any{
		"baseUrl":        "https://api.example.com/v1",
		"apiKey":         "k",
		"embeddingModel": "text-embedding-3-large",
	}, fallback)
	if cfg.BaseURL != "https://api.example.com/v1" || cfg.APIKey != "k" || cfg.Model != "text-embedding-3-large" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	// 环境变量显式值优先
	cfg = FromSettings(map[string]any{"baseUrl": "https://settings", "embeddingModel": "settings-model"}, Config{
		BaseURL: "https://env", Model: "env-model",
	})
	if cfg.BaseURL != "https://env" || cfg.Model != "env-model" {
		t.Fatalf("environment must win: %+v", cfg)
	}
}

func TestReadyRules(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want bool
	}{
		{"empty", Config{}, false},
		{"bad url", Config{BaseURL: "://x", Model: "m", APIKey: "k"}, false},
		{"remote without key", Config{BaseURL: "https://api.example.com/v1", Model: "m"}, false},
		{"remote with key", Config{BaseURL: "https://api.example.com/v1", Model: "m", APIKey: "k"}, true},
		{"localhost without key", Config{BaseURL: "http://localhost:11434/v1", Model: "m"}, true},
		{"private ip without key", Config{BaseURL: "http://192.168.1.5:8000/v1", Model: "m"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.Ready(); got != tc.want {
				t.Fatalf("Ready() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestConfigStringHidesKey(t *testing.T) {
	cfg := Config{BaseURL: "https://api.example.com/v1", APIKey: "super-secret", Model: "m"}
	if s := cfg.String(); strings.Contains(s, "super-secret") {
		t.Fatalf("String leaked key: %s", s)
	}
}
