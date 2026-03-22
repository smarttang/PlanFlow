package user

import (
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func Login(ctx iris.Context) {
	var dto LoginDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	result, err := PerformLogin(&dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, result)
}

func GetProfile(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	if userID == 0 {
		response.ErrorWithCode(ctx, response.CodeUnauthorized)
		return
	}
	vo, err := GetUserByID(userID)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, vo)
}
