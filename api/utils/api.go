package utils

import (
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/yanxinfire/cloud-platform/api/types"

	"github.com/gin-gonic/gin"
)

func AssembleResponse(c *gin.Context, data interface{}, err error) {
	code := http.StatusOK
	if err != nil {
		logrus.Error(err)
		code = http.StatusInternalServerError
		c.JSON(code, types.FailResponse{
			APIVersion: APIVersion,
			Error: types.RespErr{
				Code:    code,
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(code, types.SuccessResponse{
		APIVersion: APIVersion,
		Data:       data,
	})
}
