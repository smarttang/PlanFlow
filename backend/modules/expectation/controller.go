package expectation

import (
	"planflow/internal/middleware"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func RegisterRoutes(party iris.Party) {
	r := party.Party("/expectations", middleware.Auth())
	r.Get("/", list)
	r.Post("/", create)
	r.Get("/{id:uint}", getByID)
	r.Put("/{id:uint}", update)
	r.Delete("/{id:uint}", delete)
}

func list(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	page := ctx.URLParamIntDefault("page", 1)
	pageSize := ctx.URLParamIntDefault("page_size", 20)
	list, total, err := List(userID, page, pageSize)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Page(ctx, list, total, page, pageSize)
}

func create(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto CreateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := Create(userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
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

func update(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto UpdateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := Update(id, userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func delete(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	if err := Delete(id, userID); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}
