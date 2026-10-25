package embedding

import (
	"encoding/json"
	"errors"
	"math"
)

// EncodeVector 把向量编码成 JSON 数组字符串（biz_embedding.vector 的存储格式）。
// float32 的 JSON 编码是往返安全的，不会丢失精度。
func EncodeVector(v []float32) string {
	if len(v) == 0 {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// DecodeVector 解析 JSON 数组字符串；空数组或非法 JSON 返回错误。
func DecodeVector(s string) ([]float32, error) {
	if s == "" {
		return nil, errors.New("embedding: empty vector")
	}
	var v []float32
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return nil, err
	}
	if len(v) == 0 {
		return nil, errors.New("embedding: empty vector")
	}
	return v, nil
}

// Cosine 计算余弦相似度。维度不一致、空向量或零向量返回 0；结果钳制到 [-1,1]，
// 避免浮点误差让“相同向量”出现 1.0000000000000002。
func Cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		na += x * x
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	score := dot / (math.Sqrt(na) * math.Sqrt(nb))
	if score > 1 {
		return 1
	}
	if score < -1 {
		return -1
	}
	return score
}
