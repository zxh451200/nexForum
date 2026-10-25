package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
)

// 分类错误：上游响应体和密钥细节不进入错误文本。
var (
	ErrDisabled = errors.New("embedding: disabled")
	ErrBadInput = errors.New("embedding: bad input")
	ErrTimeout  = errors.New("embedding: upstream timeout")
	ErrUpstream = errors.New("embedding: upstream error")
)

// maxResponseBytes 限制上游响应体，防止被异常服务撑爆内存。
const maxResponseBytes = 8 << 20

// Client 是 OpenAI 兼容 Embeddings 客户端。零值不可用；用 New 或直接设置 Config。
type Client struct {
	HTTP   *http.Client
	Config Config
}

// New 用给定配置创建客户端。
func New(cfg Config) *Client { return &Client{Config: cfg.Normalize()} }

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{
		// 不跟随重定向：避免把带 Key 的请求转发到别处。
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed 调用 POST {base}/embeddings，返回与 texts 一一对应的向量。
// 校验返回条数与维度一致；超时、上游非 2xx、响应体过大都返回分类错误。
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if c == nil {
		return nil, ErrDisabled
	}
	cfg := c.Config.Normalize()
	if !cfg.Ready() {
		return nil, ErrDisabled
	}
	if len(texts) == 0 {
		return nil, ErrBadInput
	}
	body, err := json.Marshal(embedRequest{Model: cfg.Model, Input: texts})
	if err != nil {
		return nil, fmt.Errorf("%w: encode", ErrBadInput)
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.endpoint(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%w: request", ErrUpstream)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, classify(ctx, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, classify(ctx, err)
	}
	if len(raw) > maxResponseBytes {
		return nil, fmt.Errorf("%w: response too large", ErrUpstream)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	var out embedResponse
	if json.Unmarshal(raw, &out) != nil || len(out.Data) != len(texts) {
		return nil, fmt.Errorf("%w: malformed response", ErrUpstream)
	}
	// 按 index 还原顺序；缺失 index 的上游按原顺序处理。
	sort.SliceStable(out.Data, func(i, j int) bool { return out.Data[i].Index < out.Data[j].Index })
	vectors := make([][]float32, len(out.Data))
	dim := -1
	for i, item := range out.Data {
		if len(item.Embedding) == 0 {
			return nil, fmt.Errorf("%w: empty vector", ErrUpstream)
		}
		if dim == -1 {
			dim = len(item.Embedding)
		} else if len(item.Embedding) != dim {
			return nil, fmt.Errorf("%w: dimension mismatch", ErrUpstream)
		}
		vectors[i] = item.Embedding
	}
	return vectors, nil
}

// classify 把网络错误归为超时或上游错误；不携带底层响应细节。
func classify(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrTimeout
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return ErrTimeout
	}
	return fmt.Errorf("%w: transport", ErrUpstream)
}
