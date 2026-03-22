package middleware

import (
	"runtime/debug"

	"github.com/kataras/iris/v12"
)

func Recovery() iris.Handler {
	return func(ctx iris.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := string(debug.Stack())
				ctx.Application().Logger().Errorf("panic: %v\n%s", err, stack)
				ctx.StatusCode(500)
				ctx.JSON(iris.Map{"code": 500, "message": "服务器内部错误"})
			}
		}()
		ctx.Next()
	}
}
