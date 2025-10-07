package deployment

import (
	"context"
	"time"

	"github.com/yanxinfire/cloud-platform/api/types"
	"github.com/yanxinfire/cloud-platform/api/utils"

	"github.com/gin-gonic/gin"
)

// createDeployment create Deployment in specified namespace of specified cluster
// @Tags Deployment
// @ID createDeployment
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param body body types.CreateDeploymentRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/deployments [post]
func (r *deploymentRouter) createDeployment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	body := types.CreateDeploymentRequest{}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	err := r.backend.CreateDeployment(ctx, cluster, namespace, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// listDeployments List Deployments in specified namespace of specified cluster
// @Tags Deployment
// @ID listDeployments
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.ListRespData{items=[]types.SingleDeployment}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/deployments [get]
func (r *deploymentRouter) listDeployments(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	var resp *types.ListRespData
	data, err := r.backend.ListDeployments(ctx, cluster, namespace)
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

// getDeployment Get specified Deployment
// @Tags Deployment
// @ID getDeployment
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param deployment path string true "Deployment name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.SingleRespData{item=types.SingleDeployment}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/deployments/{deployment} [get]
func (r *deploymentRouter) getDeployment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("deployment")
	data, err := r.backend.GetDeployment(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	resp := &types.SingleRespData{
		Item: data,
	}
	utils.AssembleResponse(c, resp, err)
}

// updateDeployment Update Deployment in specified namespace of specified cluster
// @Tags Deployment
// @ID updateDeployment
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param deployment path string true "Deployment name"
// @Param body body types.UpdateDeploymentRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/deployments/{deployment} [put]
func (r *deploymentRouter) updateDeployment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var body types.UpdateDeploymentRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("deployment")
	err := r.backend.UpdateDeployment(ctx, cluster, namespace, name, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// deleteDeployment delete specified Deployment
// @Tags Deployment
// @ID deleteDeployment
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param deployment path string true "Deployment name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/deployments/{deployment} [delete]
func (r *deploymentRouter) deleteDeployment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("deployment")
	err := r.backend.DeleteDeployment(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}
