package job

import (
	"context"
	"time"

	"github.com/yanxinfire/cloud-platform/api/types"
	"github.com/yanxinfire/cloud-platform/api/utils"

	"github.com/gin-gonic/gin"
)

// createJob create Job in specified namespace of specified cluster
// @Tags Job
// @ID createJob
// @Param cluster path string true "job name"
// @Param namespace path string true "namespace name"
// @Param body body types.CreateJobRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/jobs [post]
func (r *jobRouter) createJob(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	body := types.CreateJobRequest{}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	err := r.backend.CreateJob(ctx, cluster, namespace, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// listJobs List Jobs in specified namespace of specified cluster
// @Tags Job
// @ID listJobs
// @Param cluster path string true "job name"
// @Param namespace path string true "namespace name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.ListRespData{items=[]types.SingleJob}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/jobs [get]
func (r *jobRouter) listJobs(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	var resp *types.ListRespData
	data, err := r.backend.ListJobs(ctx, cluster, namespace)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	resp = &types.ListRespData{
		Items:        data,
		ItemsPerPage: 0,
		TotalItems:   len(data),
	}
	utils.AssembleResponse(c, resp, err)
}

// getJob Get specified Job
// @Tags Job
// @ID getJob
// @Param cluster path string true "job name"
// @Param namespace path string true "namespace name"
// @Param job path string true "job name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.SingleRespData{item=types.SingleJob}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/jobs/{job} [get]
func (r *jobRouter) getJob(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("job")
	data, err := r.backend.GetJob(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	resp := &types.SingleRespData{
		Item: data,
	}
	utils.AssembleResponse(c, resp, err)
}

// updateJob Update Job in specified namespace of specified cluster
// @Tags Job
// @ID updateJob
// @Param cluster path string true "job name"
// @Param namespace path string true "namespace name"
// @Param job path string true "job name"
// @Param body body types.UpdateJobRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/jobs/{job} [put]
func (r *jobRouter) updateJob(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var body types.UpdateJobRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("job")
	err := r.backend.UpdateJob(ctx, cluster, namespace, name, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// deleteJob delete specified Job
// @Tags Job
// @ID deleteJob
// @Param cluster path string true "job name"
// @Param namespace path string true "namespace name"
// @Param job path string true "job name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/jobs/{job} [delete]
func (r *jobRouter) deleteJob(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("job")
	err := r.backend.DeleteJob(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}
