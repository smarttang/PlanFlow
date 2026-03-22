package user

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"planflow/pkg/errors"
	"planflow/pkg/utils"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func PerformLogin(dto *LoginDTO) (*LoginVO, error) {
	var u *User
	var err error
	if strings.Contains(dto.Email, "@") {
		u, err = GetByEmail(dto.Email)
	} else {
		u, err = GetByUsername(dto.Email)
	}
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.ErrPasswordError
	}
	if u.Status != 1 {
		return nil, errors.NewBizError(403, "用户已禁用")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(dto.Password)); err != nil {
		return nil, errors.ErrPasswordError
	}
	identifier := u.Email
	if identifier == "" && u.Username != nil {
		identifier = *u.Username
	}
	token, err := utils.GenerateToken(u.ID, identifier)
	if err != nil {
		return nil, err
	}
	return &LoginVO{
		Token: token,
		User:  toVO(u),
	}, nil
}

func toVO(u *User) *UserVO {
	username := ""
	if u.Username != nil {
		username = *u.Username
	}
	realName := u.RealName
	if realName == "" {
		realName = u.Name
	}
	status := "disabled"
	if u.Status == 1 {
		status = "enabled"
	}
	return &UserVO{
		ID:        u.ID,
		Username:  username,
		RealName:  realName,
		Email:     u.Email,
		DeptID:    u.DeptID,
		Status:    status,
		CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func GetUserByID(id uint) (*UserVO, error) {
	u, err := GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrUserNotFound
		}
		return nil, err
	}
	return toVO(u), nil
}
