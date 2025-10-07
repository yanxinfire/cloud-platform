package deployment

import (
	"github.com/yanxinfire/cloud-platform/config"
	"github.com/yanxinfire/cloud-platform/internal/service/deployment"

	"github.com/gin-gonic/gin"
)

type deploymentRouter struct {
	backend deployment.Service
}

func NewDeploymentRouter(grp *gin.RouterGroup) {
	r := &deploymentRouter{
		backend: deployment.NewDeploymentService(config.RDB),
	}

	gns := grp.Group("/clusters/:cluster/namespaces/:namespace")

	gns.POST("/deployments", r.createDeployment)
	gns.GET("/deployments", r.listDeployments)
	gns.GET("/deployments/:deployment", r.getDeployment)
	gns.PUT("/deployments/:deployment", r.updateDeployment)
	gns.DELETE("/deployments/:deployment", r.deleteDeployment)
}
