package system_config

import (
	"planflow/internal/middleware"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

// RegisterRoutes 注册 system-config 路由，需 Auth
func RegisterRoutes(party iris.Party) {
	r := party.Party("/system-config", middleware.Auth())
	r.Get("/", getAll)
	r.Put("/", updateConfig)
}

func getAll(ctx iris.Context) {
	list, err := GetAll()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	encKey := GetEncryptionKey()
	response.Success(ctx, iris.Map{
		"items":                list,
		"encryptionConfigured": encKey != "",
	})
}

func updateConfig(ctx iris.Context) {
	var dto UpdateConfigDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	if err := UpdateItems(dto.Items); err != nil {
		response.HandleError(ctx, err)
		return
	}
	list, _ := GetAll()
	encKey := GetEncryptionKey()
	response.Success(ctx, iris.Map{
		"items":                list,
		"encryptionConfigured": encKey != "",
	})
}
