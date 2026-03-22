package user

type LoginDTO struct {
	Email    string `json:"email"` // 支持邮箱或用户名：含 @ 按邮箱查，否则按用户名查
	Password string `json:"password"`
}

type LoginVO struct {
	Token string  `json:"token"`
	User  *UserVO `json:"user"`
}

type UserVO struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	RealName  string `json:"realName"`
	Email     string `json:"email"`
	DeptID    *uint  `json:"dept_id"`
	Status    string `json:"status"` // "enabled" | "disabled"
	CreatedAt string `json:"created_at"`
}
