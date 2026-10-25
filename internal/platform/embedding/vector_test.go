package embedding

import (
	"math"
	"testing"
)

func TestCosineIdenticalAndOrthogonal(t *testing.T) {
	a := []float32{1, 2, 3}
	if got := Cosine(a, a); math.Abs(got-1) > 1e-9 {
		t.Fatalf("identical cosine = %v, want 1", got)
	}
	if got := Cosine([]float32{1, 0}, []float32{0, 1}); math.Abs(got) > 1e-9 {
		t.Fatalf("orthogonal cosine = %v, want 0", got)
	}
	if got := Cosine([]float32{1, 0}, []float32{-1, 0}); math.Abs(got+1) > 1e-9 {
		t.Fatalf("opposite cosine = %v, want -1", got)
	}
}

func TestCosineEdgeCases(t *testing.T) {
	if got := Cosine(nil, []float32{1}); got != 0 {
		t.Fatalf("empty cosine = %v", got)
	}
	if got := Cosine([]float32{1, 2}, []float32{1}); got != 0 {
		t.Fatalf("dimension mismatch = %v", got)
	}
	if got := Cosine([]float32{0, 0}, []float32{1, 0}); got != 0 {
		t.Fatalf("zero vector = %v", got)
	}
}

func TestVectorJSONRoundTrip(t *testing.T) {
	in := []float32{0.25, -1.5, 3}
	s := EncodeVector(in)
	out, err := DecodeVector(s)
	if err != nil {
		t.Fatalf("DecodeVector: %v", err)
	}
	if len(out) != len(in) {
		t.Fatalf("len = %d, want %d", len(out), len(in))
	}
	for i := range in {
		if out[i] != in[i] {
			t.Fatalf("out[%d] = %v, want %v", i, out[i], in[i])
		}
	}
}

func TestDecodeVectorRejectsBadInput(t *testing.T) {
	for _, s := range []string{"", "[]", "not-json", `"x"`} {
		if _, err := DecodeVector(s); err == nil {
			t.Fatalf("DecodeVector(%q) succeeded, want error", s)
		}
	}
}
