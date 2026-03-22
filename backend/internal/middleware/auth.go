package middleware

import (
	"planflow/pkg/response"
	"planflow/pkg/utils"
	"strings"

	"github.com/kataras/iris/v12"
)

func Auth() iris.Handler {
	return func(ctx iris.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.ErrorWithCode(ctx, response.CodeUnauthorized)
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(ctx, response.CodeUnauthorized, "Token格式错误")
			return
		}
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			response.ErrorWithCode(ctx, response.CodeTokenInvalid)
			return
		}
		ctx.Values().Set("user_id", claims.UserID)
		ctx.Values().Set("email", claims.Email)
		ctx.Next()
	}
}
