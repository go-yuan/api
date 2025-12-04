package middleware

import (
	"bytes"
	"io"

	"github.com/gin-gonic/gin"
)

// 目前只做POST请求
func RequestLog() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		body, _ := ctx.GetRawData()
		ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		// logger.Infof(ctx, "请求path[%s],请求method[%s],请求param[%+v]",
		// 	ctx.Request.URL.Path,
		// 	ctx.Request.Method,
		// 	regexp.MustCompile(`\s+`).ReplaceAllString(string(body), ""),
		// )

		ctx.Next()
	}
}
