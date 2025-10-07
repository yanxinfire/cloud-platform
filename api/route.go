package api

import (
	"fmt"
	"net/http"
	"os"

	"github.com/yanxinfire/cloud-platform/api/utils"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// swagger json data
	_ "github.com/yanxinfire/cloud-platform/api/docs"
)

// @title cloud-platform Restful API
// @description An API.
// @version 0.1.0
// @description cloud-platform
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host 127.0.0.1:8090
// @BasePath /api/v1/cloud
func (s *APIServer) setupRoute() http.Handler {
	// cloud-platform.yanxin.cn
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	initMiddleware(router)
	api := router.Group(utils.RootPath).Group("/" + utils.APIVersion).Group("/" + utils.ModuleName)
	swaggers := router.Group("/swagger")
	{
		url := ginSwagger.URL("/swagger/swagger.json")
		swaggers.GET("/*any", s.SwaggerJSON, ginSwagger.WrapHandler(swaggerFiles.Handler, url))
	}
	for _, g := range s.groups {
		g(api)
	}
	router.NoRoute(utils.NoRoute())
	return router
}

func getLogConfig() gin.LoggerConfig {
	return gin.LoggerConfig{
		Output: os.Stdout,
		Formatter: func(param gin.LogFormatterParams) string {
			return fmt.Sprintf("%v | %3d | %13v | %15s | %-7s %s | %s\n",
				param.TimeStamp.Format("2006/01/02 - 15:04:05"),
				param.StatusCode,
				param.Latency,
				param.ClientIP,
				param.Method,
				param.Path,
				param.ErrorMessage,
			)
		},
	}
}

func initMiddleware(router *gin.Engine) {
	router.Use(gin.LoggerWithConfig(getLogConfig()))
	router.Use(utils.SetRequestID())
	router.Use(gin.Recovery())
	router.Use(utils.ValidateHeaders())
}
