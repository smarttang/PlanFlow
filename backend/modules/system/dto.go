package system

// CreateUserDTO 创建用户
type CreateUserDTO struct {
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	RealName string   `json:"realName"`
	Status   string   `json:"status"` // enabled | disabled
	RoleIds  []uint   `json:"roleIds"`
}

// UpdateUserDTO 更新用户
type UpdateUserDTO struct {
	Username string   `json:"username"`
	Email    string   `json:"email"`
	RealName string   `json:"realName"`
	Status   string   `json:"status"`
	RoleIds  []uint   `json:"roleIds"`
}

// UpdatePasswordDTO 修改密码
type UpdatePasswordDTO struct {
	Password string `json:"password"`
}

// UserListItem 用户列表项
type UserListItem struct {
	ID        uint     `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	RealName  string   `json:"realName"`
	RoleIds   []uint   `json:"roleIds"`
	Status    string   `json:"status"` // enabled | disabled
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

// CreateRoleDTO 创建角色
type CreateRoleDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsDefault   bool   `json:"isDefault"`
}

// UpdateRoleDTO 更新角色
type UpdateRoleDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsDefault   bool   `json:"isDefault"`
}

// RoleListItem 角色列表项
type RoleListItem struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsDefault   bool   `json:"isDefault"`
}

// PermissionItem 权限项（用于角色权限树）
type PermissionItem struct {
	ID        uint             `json:"id"`
	Code      string           `json:"code"`
	Name      string           `json:"name"`
	Type      string           `json:"type"`
	Children  []PermissionItem `json:"children,omitempty"`
	CanCreate bool             `json:"canCreate"`
	CanRead   bool             `json:"canRead"`
	CanUpdate bool             `json:"canUpdate"`
	CanDelete bool             `json:"canDelete"`
}

// RolePermissionInput 保存角色权限时的单项
type RolePermissionInput struct {
	PermissionID uint  `json:"permissionId"`
	CanCreate    bool  `json:"canCreate"`
	CanRead      bool  `json:"canRead"`
	CanUpdate    bool  `json:"canUpdate"`
	CanDelete    bool  `json:"canDelete"`
}

// SaveRolePermissionsDTO 保存角色权限
type SaveRolePermissionsDTO struct {
	Permissions []RolePermissionInput `json:"permissions"`
}

// CreatePermissionDTO 创建权限
type CreatePermissionDTO struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentID    uint   `json:"parentId"`
	Type        string `json:"type"` // menu | function | data
	SortOrder   int    `json:"sortOrder"`
	Disabled    bool   `json:"disabled"`
}

// UpdatePermissionDTO 更新权限
type UpdatePermissionDTO struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentID    uint   `json:"parentId"`
	Type        string `json:"type"`
	SortOrder   int    `json:"sortOrder"`
	Disabled    bool   `json:"disabled"`
}

// PermissionListItem 权限列表项
type PermissionListItem struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentID    uint   `json:"parentId"`
	Type        string `json:"type"`
	SortOrder   int    `json:"sortOrder"`
	Disabled    bool   `json:"disabled"`
}
