package handle

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-yuan/api"
	"github.com/go-yuan/constant"
	"gorm.io/gorm"
)

type Response struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	TraceId   string `json:"trace_id"`
	Timestamp int64  `json:"timestamp"`
}

type ResponseData struct {
	Response
	Data any `json:"data"`
}

func Exception(ctx *gin.Context, err api.Error) {
	ctx.JSON(http.StatusOK, &Response{
		Code:      err.Code,
		Message:   err.Message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
	ctx.Abort()
}

// 成功
func (resp Response) Success(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, Response{
		Code:      api.Success.Code,
		Message:   api.Success.Message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}

func (Response) SuccessMessage(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusOK, &Response{
		Code:      api.Success.Code,
		Message:   message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}
func (Response) SuccessData(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, &ResponseData{
		Response: Response{
			Code:      api.Success.Code,
			Message:   api.Success.Message,
			TraceId:   ctx.GetString(constant.RequestTraceId),
			Timestamp: time.Now().Unix(),
		},
		Data: data,
	})
}

// 失败
func (Response) Fail(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, &Response{
		Code:      api.Fail.Code,
		Message:   api.Fail.Message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}

func (Response) FailMessage(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusOK, &Response{
		Code:      api.Fail.Code,
		Message:   message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}

func (Response) FailError(ctx *gin.Context, err error) {
	if err == gorm.ErrRecordNotFound {
		err = fmt.Errorf("未查询到该记录信息")
	}

	ctx.JSON(http.StatusOK, &Response{
		Code:      api.Fail.Code,
		Message:   err.Error(),
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}

// FailCode 根据code返回失败
func (Response) FailErrorX(ctx *gin.Context, err api.Error) {
	ctx.JSON(http.StatusOK, &Response{
		Code:      err.Code,
		Message:   err.Message,
		TraceId:   ctx.GetString(constant.RequestTraceId),
		Timestamp: time.Now().Unix(),
	})
}
