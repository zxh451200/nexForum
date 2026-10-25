package attachment

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"nexforum--git/core/storage"
	"nexforum--git/pkg/idgen"
)

const (
	// maxUploadBytes 是单个附件的上限（10MB）。multipart 解析时再留 1MB 余量给表单头。
	maxUploadBytes   = 10 << 20
	maxFileNameBytes = 255
	sniffLen         = 512
)

// allowedMIMETypes 是允许上传的内容类型及对应扩展名。顺序无意义，用于扩展名二次校验。
var allowedMIMETypes = map[string][]string{
	"image/png":       {".png"},
	"image/jpeg":      {".jpg", ".jpeg"},
	"image/gif":       {".gif"},
	"image/webp":      {".webp"},
	"application/pdf": {".pdf"},
	"text/plain":      {".txt"},
	"application/zip": {".zip"},
}

// allowedExtensions 是上面所有扩展名的并集，供存储键生成时兜底校验。
var allowedExtensions = func() map[string]bool {
	out := map[string]bool{}
	for _, exts := range allowedMIMETypes {
		for _, ext := range exts {
			out[ext] = true
		}
	}
	return out
}()

// sanitizeFileName 清洗客户端文件名：去掉路径、控制字符与平台非法字符，按字节截断到 255。
// 只用于展示与 Content-Disposition，绝不参与磁盘路径拼接。
func sanitizeFileName(raw string) string {
	name := strings.ReplaceAll(raw, "\\", "/")
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r == 0 || r < 0x20 || r == 0x7f:
			continue // 控制字符（含 CR/LF/TAB）直接丢弃，防响应头注入
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			continue // Unicode 双向控制符，避免文件名展示被反转
		case strings.ContainsRune(`/\:*?"<>|`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	name = strings.Trim(b.String(), " .")
	if name == "" {
		return "file"
	}
	name = trimFileNameBytes(name, maxFileNameBytes)
	if name == "" {
		return "file"
	}
	return name
}

// trimFileNameBytes 按 UTF-8 字节截断但保留扩展名，保证不切断多字节字符。
func trimFileNameBytes(name string, max int) string {
	if len(name) <= max {
		return name
	}
	ext := path.Ext(name)
	if len(ext) > 32 || len(ext) >= max {
		ext = ""
	}
	base := strings.TrimSuffix(name, ext)
	limit := max - len(ext)
	var b strings.Builder
	for _, r := range base {
		n := utf8.RuneLen(r)
		if n < 0 {
			n = 1
		}
		if b.Len()+n > limit {
			break
		}
		b.WriteRune(r)
	}
	out := strings.TrimRight(b.String(), " .")
	if out == "" {
		return "file" + ext
	}
	return out + ext
}

// looksSVG 在嗅探前识别 SVG（Go 的 DetectContentType 不认 <svg，会当成 text/plain）。
func looksSVG(head []byte) bool {
	s := strings.ToLower(strings.TrimSpace(string(head)))
	s = strings.TrimPrefix(s, "\ufeff")
	return strings.HasPrefix(s, "<svg") ||
		(strings.HasPrefix(s, "<?xml") && strings.Contains(s, "<svg")) ||
		strings.HasPrefix(s, "<!doctype svg")
}

// validateUpload 用文件头校验真实内容类型，再按扩展名白名单二次校验。
// 返回入库用的规范 MIME 与扩展名；SVG / HTML / JS 一律拒绝。
func validateUpload(fileName string, head []byte) (string, string, error) {
	if looksSVG(head) {
		return "", "", errors.New("不允许上传 SVG 文件")
	}
	detected := http.DetectContentType(head)
	mimeType, _, err := mime.ParseMediaType(detected)
	if err != nil || mimeType == "" {
		return "", "", errors.New("无法识别文件类型")
	}
	switch mimeType {
	case "text/html", "application/xhtml+xml",
		"text/javascript", "application/javascript",
		"text/ecmascript", "application/ecmascript",
		"image/svg+xml":
		return "", "", errors.New("不允许上传 HTML、脚本或 SVG 文件")
	}
	exts, ok := allowedMIMETypes[mimeType]
	if !ok {
		return "", "", fmt.Errorf("不支持的文件类型：%s", mimeType)
	}
	ext := strings.ToLower(path.Ext(fileName))
	if ext == "" {
		return "", "", errors.New("文件必须有扩展名")
	}
	for _, allowed := range exts {
		if ext == allowed {
			return mimeType, ext, nil
		}
	}
	return "", "", fmt.Errorf("文件扩展名 %s 与内容类型 %s 不匹配", ext, mimeType)
}

// sameExtension 判断 ext 是否属于白名单（不含点号的写法不接受）。
func sameExtension(ext string) bool { return allowedExtensions[strings.ToLower(ext)] }

// safeMime 只回放白名单内的 MIME；脏数据一律按二进制流处理。
func safeMime(stored string) string {
	base, _, err := mime.ParseMediaType(strings.ToLower(strings.TrimSpace(stored)))
	if err != nil {
		return "application/octet-stream"
	}
	if _, ok := allowedMIMETypes[base]; !ok {
		return "application/octet-stream"
	}
	return base
}

// buildStorageKey 生成对象键：<租户>/<yyyymmdd>/<雪花ID><扩展名>。
// 用户文件名不参与生成；ext 必须命中白名单。
func buildStorageKey(tenantID, attachmentID idgen.ID, ext string, now time.Time) (string, error) {
	if tenantID <= 0 || attachmentID <= 0 {
		return "", errors.New("attachment: invalid tenant or attachment id")
	}
	ext = strings.ToLower(strings.TrimSpace(ext))
	if !sameExtension(ext) {
		return "", fmt.Errorf("attachment: unsafe extension %q", ext)
	}
	key := fmt.Sprintf("%d/%s/%d%s", int64(tenantID), now.UTC().Format("20060102"), int64(attachmentID), ext)
	if err := validateStorageKey(key); err != nil {
		return "", err
	}
	return key, nil
}

// validateStorageKey 要求键本身已经是 filepath.Clean 后的相对路径，且不含 ..、绝对路径、
// 反斜杠或空段；存储驱动还会再校验一次，这里是业务侧的前置防线。
func validateStorageKey(key string) error {
	if key == "" || len(key) > 900 || strings.ContainsAny(key, "\\:\x00") {
		return fmt.Errorf("%w: %q", storage.ErrInvalidKey, key)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(key)))
	if clean != key || clean == "." || clean == ".." ||
		strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") ||
		strings.Contains(clean, "/../") {
		return fmt.Errorf("%w: %q", storage.ErrInvalidKey, key)
	}
	return storage.ValidateKey(clean)
}

// contentDisposition 生成 RFC 6266 / RFC 5987 的下载头：ASCII 回退 + filename* 的 UTF-8 百分号编码。
func contentDisposition(fileName string) string {
	name := sanitizeFileName(fileName)
	fallback := asciiFallback(name)
	if fallback == "" {
		fallback = "download"
	}
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, fallback, rfc5987Encode(name))
}

// asciiFallback 只保留字母、数字、点、横线、下划线与空格；其余一律替换为下划线。
// 收窄字符集比 RFC 允许的 quoted-string 更严格，避免代理对文件名做二次解析。
func asciiFallback(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == '_' || r == '-' || r == ' ':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// rfc5987Encode 按 RFC 5987 的 attr-char 集合对 UTF-8 字节做百分号编码。
// 空格编码为 %20（不是表单编码的 +），非 ASCII 字节逐字节编码。
func rfc5987Encode(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 3)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isAttrChar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte("0123456789ABCDEF"[c>>4])
		b.WriteByte("0123456789ABCDEF"[c&0x0f])
	}
	return b.String()
}

func isAttrChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return strings.IndexByte("!#$&+-.^_`|~", c) >= 0
}

// publicDownloadURL 是 API 里返回的相对下载地址。
func publicDownloadURL(id idgen.ID) string {
	return "/api/v1/public/attachments/" + id.String()
}

// topicVisibility 是主题可见性判断所需的字段（从 topic + category 查询结果填充）。
type topicVisibility struct {
	Status         string
	OrganizationID idgen.ID
	CategoryPublic bool
}

// public 判定游客可见：已发布、不属于组织、分类公开。
func (v topicVisibility) public() bool {
	return v.Status == "published" && v.OrganizationID == 0 && v.CategoryPublic
}

// canViewTopic 判定查看者能否访问非公开主题：本人（作者）、超管、组织成员。
// 公开主题对所有人（含匿名）可见；匿名访问私有主题一律拒绝。
func canViewTopic(v topicVisibility, topicAuthor, viewer idgen.ID, super bool, orgRole string) bool {
	if v.public() {
		return true
	}
	if viewer == 0 {
		return false
	}
	if super || viewer == topicAuthor {
		return true
	}
	return v.OrganizationID != 0 && orgRole != ""
}

// deletedStatus 把 status 标为 deleted 的内容视为已软删除（当前 schema 无 deleted_at 列）。
func deletedStatus(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "deleted")
}

// parseRangeHeader 解析单段 Range；不认识或多段时返回 nil（按 RFC 7233 忽略，返回整个文件）。
func parseRangeHeader(h string) *storage.Range {
	spec, ok := strings.CutPrefix(strings.TrimSpace(h), "bytes=")
	if !ok || strings.Contains(spec, ",") {
		return nil
	}
	left, right, ok := strings.Cut(spec, "-")
	if !ok {
		return nil
	}
	if left == "" {
		n, err := strconv.ParseInt(right, 10, 64)
		if err != nil || n <= 0 {
			return nil
		}
		return &storage.Range{Start: -n, End: -1}
	}
	start, err := strconv.ParseInt(left, 10, 64)
	if err != nil || start < 0 {
		return nil
	}
	if right == "" {
		return &storage.Range{Start: start, End: -1}
	}
	end, err := strconv.ParseInt(right, 10, 64)
	if err != nil || end < start {
		return nil
	}
	return &storage.Range{Start: start, End: end}
}
