package preference

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
	_ "time/tzdata" // 让 Windows 等无系统 tzdata 的环境也能校验 IANA 时区

	"golang.org/x/text/language"

	"nexforum--git/core/response"
)

const maxLangPrefs = 5

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

// validateLocale 校验并规范化 BCP 47 语言标签（如 zh-hans -> zh-Hans）。
func validateLocale(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", badReq("语言标签不能为空")
	}
	if strings.ContainsAny(v, "_ ") {
		return "", badReq("语言标签必须使用 BCP 47 格式（如 zh-Hans）")
	}
	tag, err := language.Parse(v)
	if err != nil || tag == language.Und {
		return "", badReq("无效的语言标签")
	}
	return tag.String(), nil
}

// validateTimezone 只接受 IANA 时区名（如 Asia/Shanghai、UTC），拒绝固定偏移写法。
func validateTimezone(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", badReq("时区不能为空")
	}
	if _, err := time.LoadLocation(v); err != nil {
		return "", badReq("无效的 IANA 时区")
	}
	return v, nil
}

// validateLangPrefs 去重、校验语言与权重，并按权重降序返回。
func validateLangPrefs(in []LangPref) ([]LangPref, error) {
	if len(in) > maxLangPrefs {
		return nil, badReq("内容语言偏好最多 5 项")
	}
	seen := make(map[string]bool, len(in))
	out := make([]LangPref, 0, len(in))
	for _, p := range in {
		lang, err := validateLocale(p.Lang)
		if err != nil {
			return nil, err
		}
		if p.Weight < 0 || p.Weight > 1 {
			return nil, badReq("权重必须在 0 到 1 之间")
		}
		if seen[lang] {
			continue
		}
		seen[lang] = true
		out = append(out, LangPref{Lang: lang, Weight: p.Weight})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Weight > out[j].Weight })
	return out, nil
}

func marshalLangPrefs(prefs []LangPref) string {
	b, err := json.Marshal(prefs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// unmarshalLangPrefs 容忍脏数据：解析失败返回空数组。
func unmarshalLangPrefs(s string) []LangPref {
	out := []LangPref{}
	if strings.TrimSpace(s) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return []LangPref{}
	}
	if out == nil {
		return []LangPref{}
	}
	return out
}
