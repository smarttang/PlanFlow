package completed

import (
	"planflow/internal/middleware"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func RegisterRoutes(party iris.Party) {
	r := party.Party("/completed", middleware.Auth())
	r.Get("/", list)
	r.Get("/{id:uint}", getByID)
}

func list(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	page := ctx.URLParamIntDefault("page", 1)
	pageSize := ctx.URLParamIntDefault("page_size", 20)
	date := ctx.URLParam("date")
	list, total, err := List(userID, page, pageSize, date)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Page(ctx, list, total, page, pageSize)
}

func getByID(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	item, err := GetByID(id, userID)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}
