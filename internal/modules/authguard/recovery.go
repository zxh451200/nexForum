package authguard

import (
	"crypto/rand"
	"strings"
)

const (
	recoveryCodeLen  = 10
	recoveryCodeQty  = 10
	recoveryAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// newRecoveryCode 生成 XXXXX-XXXXX 形式的恢复码；字母表恰好 32 个字符，&31 取样无偏。
func newRecoveryCode() (string, error) {
	buf := make([]byte, recoveryCodeLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, 0, recoveryCodeLen+1)
	for i, b := range buf {
		if i == recoveryCodeLen/2 {
			out = append(out, '-')
		}
		out = append(out, recoveryAlphabet[int(b)&31])
	}
	return string(out), nil
}

// normalizeRecoveryCode 让用户输入忽略大小写、分隔符与空白。
func normalizeRecoveryCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		switch r {
		case '-', ' ', '\t', '\n', '\r':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
