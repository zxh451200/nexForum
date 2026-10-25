package aiassist

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// authClaims 取当前用户 ID；未登录时写入 401 并返回 0。
func authClaims(c *gin.Context) idgen.ID {
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return 0
	}
	return cl.UserID
}
