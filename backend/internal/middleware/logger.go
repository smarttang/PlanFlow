package middleware

import (
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
)

func Logger() iris.Handler {
	return func(ctx iris.Context) {
		traceID := ctx.GetHeader("X-Request-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}
		ctx.Values().Set("trace_id", traceID)
		ctx.Header("X-Request-ID", traceID)

		start := time.Now()
		ctx.Next()
		elapsed := time.Since(start)
		ctx.Application().Logger().Infof("[%s] %s %s %d %v",
			traceID, ctx.Method(), ctx.Path(), ctx.GetStatusCode(), elapsed)
	}
}
