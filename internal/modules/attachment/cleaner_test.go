package attachment

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/storage"
)

func TestResolveCleanInterval(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want time.Duration
	}{
		{"empty uses default", "", defaultCleanInterval},
		{"invalid uses default", "not-a-duration", defaultCleanInterval},
		{"zero disables", "0", 0},
		{"thirty minutes", "30m", 30 * time.Minute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveCleanInterval(tc.raw, zap.NewNop()); got != tc.want {
				t.Fatalf("resolveCleanInterval(%q) = %s, want %s", tc.raw, got, tc.want)
			}
		})
	}
}

func TestStartCleanerDisabledInterval(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Minute} {
		stop := StartCleaner(&gorm.DB{}, nil, zap.NewNop(), interval)
		if stop == nil {
			t.Fatal("stop must not be nil")
		}
		stop()
		stop() // 幂等
	}
}

func TestStartCleanerNilDeps(t *testing.T) {
	stop := StartCleaner(nil, nil, nil, time.Hour)
	if stop == nil {
		t.Fatal("stop must not be nil")
	}
	stop()
	stop()
}

func TestCleanOrphansNilDeps(t *testing.T) {
	blobs, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("new local storage: %v", err)
	}
	if _, _, err := CleanOrphans(context.Background(), nil, blobs, nil); err == nil {
		t.Fatal("nil db must return an error")
	}
	if _, _, err := CleanOrphans(context.Background(), &gorm.DB{}, nil, nil); err == nil {
		t.Fatal("nil storage must return an error")
	}
}
