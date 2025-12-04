package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-yuan/constant"
)

func CatchException() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// logger.Errorf(ctx, "接口%s触发异常捕获: %+v, 堆栈信息: %+v", ctx.Request.URL.Path, err, string(debug.Stack()))
				id, _ := ctx.Get(constant.RequestTraceId)
				// ctx.JSON(http.StatusOK, handle.ResponseBase{
				// 	Code:      Exception.Code,
				// 	Message:   Exception.Message,
				// 	TraceId:   id.(string),
				// 	Timestamp: time.Now().Unix(),
				// })
				fmt.Println(id)
			}
		}()

		ctx.Next()
	}
}
