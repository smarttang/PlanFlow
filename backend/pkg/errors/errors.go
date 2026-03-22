package errors

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const (
	CodeInvalidParams   = 400
	CodeUnauthorized    = 401
	CodeForbidden       = 403
	CodeNotFound        = 404
	CodeConflict        = 409
	CodeDatabaseError   = 501
	CodeUserNotFound    = 1001
	CodeUserExists      = 1002
	CodePasswordError   = 1003
	CodeTokenInvalid    = 1005
)

type BizError struct {
	Code    int
	Message string
	Err     error
}

func (e *BizError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func NewBizError(code int, message string) *BizError {
	return &BizError{Code: code, Message: message}
}

func WrapBizError(code int, message string, err error) *BizError {
	return &BizError{Code: code, Message: message, Err: err}
}

func IsBizError(err error) (*BizError, bool) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		return bizErr, true
	}
	return nil, false
}

var (
	ErrInvalidParams = NewBizError(CodeInvalidParams, "请求参数错误")
	ErrUnauthorized  = NewBizError(CodeUnauthorized, "未授权")
	ErrForbidden     = NewBizError(CodeForbidden, "权限不足")
	ErrNotFound      = NewBizError(CodeNotFound, "资源不存在")
	ErrUserNotFound  = NewBizError(CodeUserNotFound, "用户不存在")
	ErrUserExists    = NewBizError(CodeUserExists, "用户已存在")
	ErrPasswordError = NewBizError(CodePasswordError, "密码错误")
)

func HandleDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return NewBizError(CodeConflict, "数据已存在")
	}
	return WrapBizError(CodeDatabaseError, "数据库操作失败", err)
}
