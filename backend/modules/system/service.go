package system

import (
	"strings"

	"gorm.io/gorm"

	"planflow/config"
	"planflow/modules/expectation"
	"planflow/modules/permission"
	"planflow/modules/role"
	"planflow/modules/task"
	"planflow/modules/user"
	"planflow/pkg/errors"
	"planflow/pkg/response"
)

// ---------- 用户 ----------

func ListUsers() ([]UserListItem, error) {
	var users []user.User
	if err := config.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	out := make([]UserListItem, 0, len(users))
	for _, u := range users {
		var roleIds []uint
		config.DB.Model(&user.UserRole{}).Where("user_id = ?", u.ID).Pluck("role_id", &roleIds)
		status := "disabled"
		if u.Status == 1 {
			status = "enabled"
		}
		username := ""
		if u.Username != nil {
			username = *u.Username
		}
		realName := u.RealName
		if realName == "" {
			realName = u.Name
		}
		out = append(out, UserListItem{
			ID:        u.ID,
			Username:  username,
			Email:     u.Email,
			RealName:  realName,
			RoleIds:   roleIds,
			Status:    status,
			CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: u.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return out, nil
}

func CreateUser(dto *CreateUserDTO) (*UserListItem, error) {
	// 检查 username 唯一
	if dto.Username != "" {
		exist, _ := user.GetByUsername(dto.Username)
		if exist != nil {
			return nil, errors.NewBizError(response.CodeUserExists, "用户名已存在")
		}
	}
	// 检查 email 唯一（若有）
	if dto.Email != "" {
		exist, _ := user.GetByEmail(dto.Email)
		if exist != nil {
			return nil, errors.NewBizError(response.CodeUserExists, "邮箱已存在")
		}
	}
	hashed, err := user.HashPassword(dto.Password)
	if err != nil {
		return nil, err
	}
	status := 1
	if dto.Status == "disabled" {
		status = 0
	}
	u := &user.User{
		Username: ptrStr(dto.Username),
		Email:    dto.Email,
		RealName: dto.RealName,
		Name:     dto.RealName,
		Password: hashed,
		Status:   status,
	}
	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		for _, rid := range dto.RoleIds {
			if err := tx.Create(&user.UserRole{UserID: u.ID, RoleID: rid}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return GetUser(u.ID)
}

func GetUser(id uint) (*UserListItem, error) {
	u, err := user.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "用户不存在")
		}
		return nil, err
	}
	var roleIds []uint
	config.DB.Model(&user.UserRole{}).Where("user_id = ?", u.ID).Pluck("role_id", &roleIds)
	status := "disabled"
	if u.Status == 1 {
		status = "enabled"
	}
	username := ""
	if u.Username != nil {
		username = *u.Username
	}
	realName := u.RealName
	if realName == "" {
		realName = u.Name
	}
	return &UserListItem{
		ID:        u.ID,
		Username:  username,
		Email:     u.Email,
		RealName:  realName,
		RoleIds:   roleIds,
		Status:    status,
		CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: u.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func UpdateUser(id uint, dto *UpdateUserDTO) (*UserListItem, error) {
	u, err := user.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "用户不存在")
		}
		return nil, err
	}
	if dto.Username != "" {
		exist, _ := user.GetByUsername(dto.Username)
		if exist != nil && exist.ID != id {
			return nil, errors.NewBizError(response.CodeUserExists, "用户名已存在")
		}
		u.Username = &dto.Username
	}
	if dto.Email != "" {
		exist, _ := user.GetByEmail(dto.Email)
		if exist != nil && exist.ID != id {
			return nil, errors.NewBizError(response.CodeUserExists, "邮箱已存在")
		}
		u.Email = dto.Email
	}
	u.RealName = dto.RealName
	u.Name = dto.RealName
	if dto.Status == "disabled" {
		u.Status = 0
	} else {
		u.Status = 1
	}
	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(u).Error; err != nil {
			return err
		}
		tx.Where("user_id = ?", id).Delete(&user.UserRole{})
		for _, rid := range dto.RoleIds {
			tx.Create(&user.UserRole{UserID: id, RoleID: rid})
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return GetUser(id)
}

func DeleteUser(id uint) error {
	if _, err := user.GetByID(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "用户不存在")
		}
		return err
	}
	config.DB.Where("user_id = ?", id).Delete(&user.UserRole{})
	return user.Delete(id)
}

func UpdateUserPassword(id uint, password string) error {
	u, err := user.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "用户不存在")
		}
		return err
	}
	hashed, err := user.HashPassword(password)
	if err != nil {
		return err
	}
	u.Password = hashed
	return user.Update(u)
}

func DisableUser(id uint) error {
	u, err := user.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "用户不存在")
		}
		return err
	}
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(u).Update("status", 0).Error; err != nil {
			return err
		}
		var tasks []task.Task
		if err := tx.Where("user_id = ? AND status NOT IN (2, 3)", id).Find(&tasks).Error; err != nil {
			return err
		}
		for _, t := range tasks {
			exp := &expectation.Expectation{
				UserID:      id,
				Title:       t.Title,
				Description: t.Description,
				ProjectName: t.ProjectName,
				Status:      0,
			}
			if err := tx.Create(exp).Error; err != nil {
				return err
			}
		}
		if len(tasks) > 0 {
			taskIDs := make([]uint, len(tasks))
			for i := range tasks {
				taskIDs[i] = tasks[i].ID
			}
			if err := tx.Where("id IN ?", taskIDs).Delete(&task.Task{}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- 角色 ----------

func ListRoles() ([]RoleListItem, error) {
	var roles []role.Role
	if err := config.DB.Find(&roles).Error; err != nil {
		return nil, err
	}
	out := make([]RoleListItem, 0, len(roles))
	for _, r := range roles {
		out = append(out, RoleListItem{
			ID:          r.ID,
			Code:        r.Code,
			Name:        r.Name,
			Description: r.Description,
			IsDefault:   r.IsDefault,
		})
	}
	return out, nil
}

func CreateRole(dto *CreateRoleDTO) (*RoleListItem, error) {
	code := "role_" + strings.ReplaceAll(strings.ToLower(dto.Name), " ", "_")
	r := &role.Role{
		Code:        code,
		Name:        dto.Name,
		Description: dto.Description,
		IsDefault:   dto.IsDefault,
	}
	if dto.IsDefault {
		config.DB.Model(&role.Role{}).Where("1=1").Update("is_default", false)
	}
	if err := config.DB.Create(r).Error; err != nil {
		return nil, err
	}
	return &RoleListItem{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsDefault:   r.IsDefault,
	}, nil
}

func GetRole(id uint) (*RoleListItem, error) {
	var r role.Role
	if err := config.DB.First(&r, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "角色不存在")
		}
		return nil, err
	}
	return &RoleListItem{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsDefault:   r.IsDefault,
	}, nil
}

func UpdateRole(id uint, dto *UpdateRoleDTO) (*RoleListItem, error) {
	var r role.Role
	if err := config.DB.First(&r, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "角色不存在")
		}
		return nil, err
	}
	r.Name = dto.Name
	r.Description = dto.Description
	r.IsDefault = dto.IsDefault
	if dto.IsDefault {
		config.DB.Model(&role.Role{}).Where("id != ?", id).Update("is_default", false)
	}
	if err := config.DB.Save(&r).Error; err != nil {
		return nil, err
	}
	return GetRole(id)
}

func DeleteRole(id uint) error {
	var r role.Role
	if err := config.DB.First(&r, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "角色不存在")
		}
		return err
	}
	config.DB.Where("role_id = ?", id).Delete(&role.RolePermission{})
	config.DB.Where("role_id = ?", id).Delete(&user.UserRole{})
	return config.DB.Delete(&role.Role{}, id).Error
}

func SetRoleDefault(id uint) error {
	var r role.Role
	if err := config.DB.First(&r, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "角色不存在")
		}
		return err
	}
	return config.DB.Transaction(func(tx *gorm.DB) error {
		tx.Model(&role.Role{}).Where("1=1").Update("is_default", false)
		tx.Model(&role.Role{}).Where("id = ?", id).Update("is_default", true)
		return nil
	})
}

func GetRolePermissionTree(roleID uint) ([]PermissionItem, error) {
	var perms []permission.Permission
	if err := config.DB.Order("sort_order, id").Find(&perms).Error; err != nil {
		return nil, err
	}
	var rps []role.RolePermission
	config.DB.Where("role_id = ?", roleID).Find(&rps)
	permMap := make(map[uint]*role.RolePermission)
	for i := range rps {
		permMap[rps[i].PermissionID] = &rps[i]
	}
	tree := buildPermissionTree(perms, nil, permMap)
	return tree, nil
}

func buildPermissionTree(perms []permission.Permission, parentID *uint, permMap map[uint]*role.RolePermission) []PermissionItem {
	var out []PermissionItem
	for _, p := range perms {
		matches := false
		if parentID == nil {
			matches = p.ParentID == nil
		} else {
			matches = p.ParentID != nil && *p.ParentID == *parentID
		}
		if matches {
			item := PermissionItem{
				ID:   p.ID,
				Code: p.Code,
				Name: p.Name,
				Type: p.Type,
			}
			if rp, ok := permMap[p.ID]; ok {
				item.CanCreate = rp.CanCreate
				item.CanRead = rp.CanRead
				item.CanUpdate = rp.CanUpdate
				item.CanDelete = rp.CanDelete
			}
			item.Children = buildPermissionTree(perms, &p.ID, permMap)
			out = append(out, item)
		}
	}
	return out
}

func SaveRolePermissions(roleID uint, perms []RolePermissionInput) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("role_id = ?", roleID).Delete(&role.RolePermission{})
		for _, p := range perms {
			rp := &role.RolePermission{
				RoleID:       roleID,
				PermissionID: p.PermissionID,
				CanCreate:    p.CanCreate,
				CanRead:      p.CanRead,
				CanUpdate:    p.CanUpdate,
				CanDelete:    p.CanDelete,
			}
			if err := tx.Create(rp).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- 权限 ----------

func ListPermissions() ([]PermissionListItem, error) {
	var perms []permission.Permission
	if err := config.DB.Order("sort_order, id").Find(&perms).Error; err != nil {
		return nil, err
	}
	out := make([]PermissionListItem, 0, len(perms))
	for _, p := range perms {
		parentID := uint(0)
		if p.ParentID != nil {
			parentID = *p.ParentID
		}
		out = append(out, PermissionListItem{
			ID:          p.ID,
			Code:        p.Code,
			Name:        p.Name,
			Description: p.Description,
			ParentID:    parentID,
			Type:        p.Type,
			SortOrder:   p.SortOrder,
			Disabled:    p.Disabled,
		})
	}
	return out, nil
}

func CreatePermission(dto *CreatePermissionDTO) (*PermissionListItem, error) {
	var count int64
	config.DB.Model(&permission.Permission{}).Where("code = ?", dto.Code).Count(&count)
	if count > 0 {
		return nil, errors.NewBizError(response.CodeConflict, "权限代码已存在")
	}
	var parentID *uint
	if dto.ParentID > 0 {
		parentID = &dto.ParentID
	}
	if dto.Type == "" {
		dto.Type = "function"
	}
	p := &permission.Permission{
		Code:        dto.Code,
		Name:        dto.Name,
		Description: dto.Description,
		ParentID:    parentID,
		Type:        dto.Type,
		SortOrder:   dto.SortOrder,
		Disabled:    dto.Disabled,
	}
	if err := config.DB.Create(p).Error; err != nil {
		return nil, err
	}
	return GetPermission(p.ID)
}

func GetPermission(id uint) (*PermissionListItem, error) {
	var p permission.Permission
	if err := config.DB.First(&p, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "权限不存在")
		}
		return nil, err
	}
	parentID := uint(0)
	if p.ParentID != nil {
		parentID = *p.ParentID
	}
	return &PermissionListItem{
		ID:          p.ID,
		Code:        p.Code,
		Name:        p.Name,
		Description: p.Description,
		ParentID:    parentID,
		Type:        p.Type,
		SortOrder:   p.SortOrder,
		Disabled:    p.Disabled,
	}, nil
}

func UpdatePermission(id uint, dto *UpdatePermissionDTO) (*PermissionListItem, error) {
	var p permission.Permission
	if err := config.DB.First(&p, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewBizError(response.CodeNotFound, "权限不存在")
		}
		return nil, err
	}
	var count int64
	config.DB.Model(&permission.Permission{}).Where("code = ? AND id != ?", dto.Code, id).Count(&count)
	if count > 0 {
		return nil, errors.NewBizError(response.CodeConflict, "权限代码已存在")
	}
	var parentID *uint
	if dto.ParentID > 0 {
		parentID = &dto.ParentID
	}
	if dto.Type == "" {
		dto.Type = "function"
	}
	p.Code = dto.Code
	p.Name = dto.Name
	p.Description = dto.Description
	p.ParentID = parentID
	p.Type = dto.Type
	p.SortOrder = dto.SortOrder
	p.Disabled = dto.Disabled
	if err := config.DB.Save(&p).Error; err != nil {
		return nil, err
	}
	return GetPermission(id)
}

func DeletePermission(id uint) error {
	var p permission.Permission
	if err := config.DB.First(&p, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewBizError(response.CodeNotFound, "权限不存在")
		}
		return err
	}
	config.DB.Where("permission_id = ?", id).Delete(&role.RolePermission{})
	return config.DB.Delete(&permission.Permission{}, id).Error
}

func ptrStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
