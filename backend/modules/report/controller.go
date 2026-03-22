package report

import (
	"planflow/internal/middleware"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func RegisterRoutes(party iris.Party) {
	r := party.Party("/report", middleware.Auth())
	r.Get("/project-hours", projectHours)
}

func projectHours(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	startDate := ctx.URLParam("start_date")
	endDate := ctx.URLParam("end_date")
	// 暂不支持管理员查全部，仅本人
	list, err := ProjectHours(userID, startDate, endDate)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}
