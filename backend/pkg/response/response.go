package response

import (
	"time"

	"github.com/kataras/iris/v12"
)

type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
	TraceID   string      `json:"trace_id,omitempty"`
}

type PageResponse struct {
	List      interface{} `json:"list"`
	Total     int64       `json:"total"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
	TotalPage int         `json:"total_page"`
}

func Success(ctx iris.Context, data interface{}) {
	resp := Response{
		Code:      SUCCESS,
		Message:   GetMsg(SUCCESS),
		Data:      data,
		Timestamp: time.Now().Unix(),
		TraceID:   ctx.Values().GetString("trace_id"),
	}
	ctx.JSON(resp)
}

func SuccessWithMsg(ctx iris.Context, message string, data interface{}) {
	resp := Response{
		Code:      SUCCESS,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
		TraceID:   ctx.Values().GetString("trace_id"),
	}
	ctx.JSON(resp)
}

func Error(ctx iris.Context, code int, message string) {
	if message == "" {
		message = GetMsg(code)
	}
	resp := Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
		TraceID:   ctx.Values().GetString("trace_id"),
	}
	httpStatus := getHTTPStatus(code)
	ctx.StatusCode(httpStatus)
	ctx.JSON(resp)
}

func ErrorWithCode(ctx iris.Context, code int) {
	Error(ctx, code, GetMsg(code))
}

func Page(ctx iris.Context, list interface{}, total int64, page, pageSize int) {
	totalPage := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPage++
	}
	pageData := PageResponse{
		List:      list,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: totalPage,
	}
	Success(ctx, pageData)
}

func getHTTPStatus(code int) int {
	switch {
	case code >= 400 && code < 500:
		return code
	case code >= 500 && code < 600:
		return code
	case code == CodeUnauthorized:
		return iris.StatusUnauthorized
	case code == CodeForbidden:
		return iris.StatusForbidden
	case code == CodeNotFound:
		return iris.StatusNotFound
	case code >= 1000:
		return iris.StatusOK
	default:
		return iris.StatusOK
	}
}
