package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-yuan/constant"
	"github.com/google/uuid"
)

func TraceId() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		traceId := ctx.Request.Header.Get(constant.RequestTraceId)
		if traceId == "" {
			traceId = strings.ReplaceAll(uuid.New().String(), "-", "")
		}
		ctx.Set(constant.RequestTraceId, traceId)
	}
}
