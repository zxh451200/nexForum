// Package langtag 统一内容语言标签（BCP 47）的校验与规范化。
// 与 preference 的界面语言校验共用同一套规则：拒绝下划线/空格写法与 und。
package langtag

import (
	"errors"
	"strings"

	"golang.org/x/text/language"
)

// ErrInvalid 表示不是合法的 BCP 47 语言标签。
var ErrInvalid = errors.New("langtag: invalid BCP 47 tag")

// Normalize 规范化语言标签；空串表示“未声明”，返回空串与 nil。
func Normalize(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	if strings.ContainsAny(v, "_ ") {
		return "", ErrInvalid
	}
	tag, err := language.Parse(v)
	if err != nil || tag == language.Und {
		return "", ErrInvalid
	}
	return tag.String(), nil
}
