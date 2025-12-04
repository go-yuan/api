package handle

import (
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Request struct{}

func (r Request) BindParam(ctx *gin.Context, param any) (err error) {
	if err = ctx.ShouldBindJSON(&param); err != nil {
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			return
		}

		trans, _ := getLocalTrans("zh")
		return removeTopStruct(errs.Translate(trans))
	}

	// 默认参数处理
	v := reflect.ValueOf(param).Elem()
	for i := 0; i < v.NumField(); i++ {
		r.parseTag(v, i)
	}
	return
}

func (r Request) parseTag(v reflect.Value, i int) {
	switch v.Field(i).Kind() {
	case reflect.Struct:
		s := v.Field(i)
		for j := 0; j < s.NumField(); j++ {
			r.parseTag(s, j)
		}
	case reflect.String:
		if v.Field(i).String() == "" {
			tagValue, tagExist := v.Type().Field(i).Tag.Lookup("default")
			if tagExist {
				v.Field(i).SetString(tagValue)
			}
		}
	case reflect.Bool:
		if !v.Field(i).Bool() {
			tagValue, tagExist := v.Type().Field(i).Tag.Lookup("default")
			if tagExist {
				v.Field(i).SetBool(tagValue == "true")
			}
		}
	case reflect.Int8, reflect.Int, reflect.Int32, reflect.Int64, reflect.Uint8, reflect.Uint, reflect.Uint32, reflect.Uint64:
		if v.Field(i).Int() == 0 {
			tagValue, tagExist := v.Type().Field(i).Tag.Lookup("default")
			if tagExist {
				num, _ := strconv.Atoi(tagValue)
				v.Field(i).SetInt(int64(num))
			}
		}
	}
}
