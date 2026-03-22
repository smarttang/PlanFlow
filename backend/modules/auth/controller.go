package auth

import (
	"planflow/internal/middleware"
	"planflow/modules/user"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func RegisterRoutes(party iris.Party) {
	party.Post("/login", user.Login)
	party.Get("/profile", middleware.Auth(), user.GetProfile)
	party.Get("/permissions", middleware.Auth(), getPermissions)
	party.Get("/menus", middleware.Auth(), getMenus)
}

func getPermissions(ctx iris.Context) {
	// Phase 2: 返回空数组，后续根据用户角色加载
	response.Success(ctx, []string{})
}

func getMenus(ctx iris.Context) {
	// Phase 2: 返回基础菜单，后续从数据库加载
	menus := []map[string]interface{}{
		{"id": 1, "path": "/expectations", "name": "期望清单", "icon": "list"},
		{"id": 2, "path": "/tasks", "name": "执行任务", "icon": "calendar"},
		{"id": 3, "path": "/completed", "name": "已完成", "icon": "check"},
		{"id": 4, "path": "/system", "name": "系统管理", "icon": "settings", "children": []map[string]interface{}{
			{"path": "/system/users", "name": "用户管理"},
			{"path": "/system/settings", "name": "系统设置"},
		}},
	}
	response.Success(ctx, menus)
}
