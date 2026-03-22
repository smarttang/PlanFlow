package system

import (
	"planflow/internal/middleware"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

// RegisterRoutes 注册 system 模块路由，需挂载到 /api/v1 下
func RegisterRoutes(party iris.Party) {
	r := party.Party("/system", middleware.Auth())
	// 用户
	r.Get("/users", listUsers)
	r.Post("/users", createUser)
	r.Get("/users/{id:uint}", getUser)
	r.Put("/users/{id:uint}", updateUser)
	r.Delete("/users/{id:uint}", deleteUser)
	r.Put("/users/{id:uint}/password", updateUserPassword)
	r.Post("/users/{id:uint}/disable", disableUser)
	// 角色
	r.Get("/roles", listRoles)
	r.Post("/roles", createRole)
	r.Get("/roles/{id:uint}", getRole)
	r.Put("/roles/{id:uint}", updateRole)
	r.Delete("/roles/{id:uint}", deleteRole)
	r.Put("/roles/{id:uint}/default", setRoleDefault)
	r.Get("/roles/{id:uint}/permissions", getRolePermissions)
	r.Put("/roles/{id:uint}/permissions", saveRolePermissions)
	// 权限
	r.Get("/permissions", listPermissions)
	r.Post("/permissions", createPermission)
	r.Get("/permissions/{id:uint}", getPermission)
	r.Put("/permissions/{id:uint}", updatePermission)
	r.Delete("/permissions/{id:uint}", deletePermission)
}

func listUsers(ctx iris.Context) {
	list, err := ListUsers()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func createUser(ctx iris.Context) {
	var dto CreateUserDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := CreateUser(&dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func getUser(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	item, err := GetUser(id)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func updateUser(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var dto UpdateUserDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := UpdateUser(id, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func deleteUser(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	if err := DeleteUser(id); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}

func updateUserPassword(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var dto UpdatePasswordDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	if err := UpdateUserPassword(id, dto.Password); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "密码已更新", nil)
}

func disableUser(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	if err := DisableUser(id); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "用户已禁用", nil)
}

func listRoles(ctx iris.Context) {
	list, err := ListRoles()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func createRole(ctx iris.Context) {
	var dto CreateRoleDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := CreateRole(&dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func getRole(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	item, err := GetRole(id)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func updateRole(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var dto UpdateRoleDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := UpdateRole(id, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func deleteRole(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	if err := DeleteRole(id); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}

func setRoleDefault(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	if err := SetRoleDefault(id); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "已设为默认角色", nil)
}

func getRolePermissions(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	tree, err := GetRolePermissionTree(id)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, tree)
}

func saveRolePermissions(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var dto SaveRolePermissionsDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	if err := SaveRolePermissions(id, dto.Permissions); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "权限已保存", nil)
}

func listPermissions(ctx iris.Context) {
	list, err := ListPermissions()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func createPermission(ctx iris.Context) {
	var dto CreatePermissionDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := CreatePermission(&dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func getPermission(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	item, err := GetPermission(id)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func updatePermission(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var dto UpdatePermissionDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := UpdatePermission(id, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func deletePermission(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	if err := DeletePermission(id); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}
