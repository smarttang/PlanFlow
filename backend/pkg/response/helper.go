package response

import (
	"planflow/pkg/errors"

	"github.com/kataras/iris/v12"
)

func HandleError(ctx iris.Context, err error) {
	if err == nil {
		return
	}
	if bizErr, ok := errors.IsBizError(err); ok {
		Error(ctx, bizErr.Code, bizErr.Message)
		return
	}
	Error(ctx, CodeServerError, err.Error())
}

func BindJSON(ctx iris.Context, obj interface{}) error {
	if err := ctx.ReadJSON(obj); err != nil {
		return errors.WrapBizError(CodeInvalidParams, "JSON解析失败", err)
	}
	return nil
}

func BindAndValidate(ctx iris.Context, obj interface{}) bool {
	if err := BindJSON(ctx, obj); err != nil {
		HandleError(ctx, err)
		return false
	}
	return true
}

func GetUintParam(ctx iris.Context, key string) (uint, error) {
	value, err := ctx.Params().GetUint(key)
	if err != nil {
		return 0, errors.WrapBizError(CodeInvalidParams, "参数格式错误", err)
	}
	return value, nil
}

func MustGetUintParam(ctx iris.Context, key string) (uint, bool) {
	value, err := GetUintParam(ctx, key)
	if err != nil {
		HandleError(ctx, err)
		return 0, false
	}
	return value, true
}

func OK(ctx iris.Context, data interface{}) {
	Success(ctx, data)
}
