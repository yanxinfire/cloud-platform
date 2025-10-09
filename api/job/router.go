package job

import (
	"github.com/yanxinfire/cloud-platform/config"
	"github.com/yanxinfire/cloud-platform/internal/service/job"

	"github.com/gin-gonic/gin"
)

type jobRouter struct {
	backend job.Service
}

func NewJobRouter(grp *gin.RouterGroup) {
	r := &jobRouter{
		backend: job.NewJobService(config.RDB),
	}

	gns := grp.Group("/clusters/:cluster/namespaces/:namespace")

	gns.POST("/jobs", r.createJob)
	gns.GET("/jobs", r.listJobs)
	gns.GET("/jobs/:job", r.getJob)
	gns.PUT("/jobs/:job", r.updateJob)
	gns.DELETE("/jobs/:job", r.deleteJob)
}
