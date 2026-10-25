package account

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func TestValidateConfirm(t *testing.T) {
	if err := validateConfirm(confirmPhrase); err != nil {
		t.Errorf("DELETE should pass: %v", err)
	}
	for _, bad := range []string{"", "delete", "DELETE ", "yes"} {
		if err := validateConfirm(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

// TestRegisterRoutes 在无数据库环境下注册全部路由，捕获 Gin 的 method+path 冲突（panic）。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
