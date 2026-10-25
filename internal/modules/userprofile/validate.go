package userprofile

import (
	"net/url"
	"strings"

	"nexforum--git/core/response"
)

const (
	maxBioRunes      = 500
	maxWebsiteRunes  = 255
	maxLocationRunes = 100
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func notFound(msg string) error { return response.NotFound("error.not_found").WithMsg(msg) }

// normalizeWebsite 校验个人网站：空串表示不填；否则必须是带主机名的 http/https 绝对地址，
// 且不允许内嵌账号密码（避免把凭据写进公开主页）。
func normalizeWebsite(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if runes := len([]rune(v)); runes > maxWebsiteRunes {
		return "", badReq("网站地址不能超过 255 个字符")
	}
	if strings.ContainsAny(v, " \t\r\n") {
		return "", badReq("网站地址不能包含空白字符")
	}
	u, err := url.Parse(v)
	if err != nil || u.Host == "" {
		return "", badReq("网站地址必须是完整的 http/https 链接")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", badReq("网站地址只支持 http/https 协议")
	}
	if u.User != nil {
		return "", badReq("网站地址不能包含账号密码")
	}
	return v, nil
}

// normalizeUpdate 去首尾空白并校验长度：bio <= 500、website <= 255、location <= 100。
func normalizeUpdate(f UpdateForm) (UpdateForm, error) {
	out := UpdateForm{
		Bio:      strings.TrimSpace(f.Bio),
		Location: strings.TrimSpace(f.Location),
	}
	if n := len([]rune(out.Bio)); n > maxBioRunes {
		return UpdateForm{}, badReq("个人简介不能超过 500 个字符")
	}
	if n := len([]rune(out.Location)); n > maxLocationRunes {
		return UpdateForm{}, badReq("所在地不能超过 100 个字符")
	}
	website, err := normalizeWebsite(f.Website)
	if err != nil {
		return UpdateForm{}, err
	}
	out.Website = website
	return out, nil
}
