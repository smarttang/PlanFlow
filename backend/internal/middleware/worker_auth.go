package middleware

import (
	"planflow/config"
	"planflow/pkg/response"
	"strings"

	"github.com/kataras/iris/v12"
)

// WorkerAuth 校验 Worker API Key，用于 /internal/* 路由
func WorkerAuth() iris.Handler {
	return func(ctx iris.Context) {
		key := ctx.GetHeader("X-Worker-Key")
		if key == "" {
			key = ctx.URLParam("worker_key")
		}
		if strings.TrimSpace(key) == "" || key != config.GlobalConfig.WorkerKey {
			response.ErrorWithCode(ctx, response.CodeUnauthorized)
			return
		}
		ctx.Next()
	}
}
