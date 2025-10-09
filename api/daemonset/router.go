package daemonset

import (
	"github.com/yanxinfire/cloud-platform/config"
	"github.com/yanxinfire/cloud-platform/internal/service/daemonset"

	"github.com/gin-gonic/gin"
)

type daemonSetRouter struct {
	backend daemonset.Service
}

func NewDaemonSetRouter(grp *gin.RouterGroup) {
	r := &daemonSetRouter{
		backend: daemonset.NewDaemonSetService(config.RDB),
	}

	gns := grp.Group("/clusters/:cluster/namespaces/:namespace")

	gns.POST("/daemonsets", r.createDaemonSet)
	gns.GET("/daemonsets", r.listDaemonSets)
	gns.GET("/daemonsets/:daemonset", r.getDaemonSet)
	gns.PUT("/daemonsets/:daemonset", r.updateDaemonSet)
	gns.DELETE("/daemonsets/:daemonset", r.deleteDaemonSet)
}
