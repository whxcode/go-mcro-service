package utils

import (
	"fmt"
	"reflect"

	"github.com/gin-gonic/gin"
)

func ShouldBindBodyWithJSON[T any](c *gin.Context) T {
	var data T

	if err := c.ShouldBindBodyWithJSON(&data); err != nil {
		expectedTypeName := reflect.TypeOf((*T)(nil)).Elem().String()
		panic(fmt.Sprintf("Parmas Error exceept [%v];Actual [%v]", expectedTypeName, err))
	}

	return data
}
