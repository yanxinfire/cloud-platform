package daemonset

import (
	"context"
	"time"

	"github.com/yanxinfire/cloud-platform/api/types"
	"github.com/yanxinfire/cloud-platform/api/utils"

	"github.com/gin-gonic/gin"
)

// createDaemonSet create DaemonSet in specified namespace of specified cluster
// @Tags DaemonSet
// @ID createDaemonSet
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param body body types.CreateDaemonSetRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/daemonsets [post]
func (r *daemonSetRouter) createDaemonSet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	body := types.CreateDaemonSetRequest{}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	err := r.backend.CreateDaemonSet(ctx, cluster, namespace, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// listDaemonSets List DaemonSets in specified namespace of specified cluster
// @Tags DaemonSet
// @ID listDaemonSets
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.ListRespData{items=[]types.SingleDaemonSet}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/daemonsets [get]
func (r *daemonSetRouter) listDaemonSets(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	var resp *types.ListRespData
	data, err := r.backend.ListDaemonSets(ctx, cluster, namespace)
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

// getDaemonSet Get specified DaemonSet
// @Tags DaemonSet
// @ID getDaemonSet
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param daemonset path string true "DaemonSet name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=types.SingleRespData{item=types.SingleDaemonSet}}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/daemonsets/{daemonset} [get]
func (r *daemonSetRouter) getDaemonSet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("daemonset")
	data, err := r.backend.GetDaemonSet(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	resp := &types.SingleRespData{
		Item: data,
	}
	utils.AssembleResponse(c, resp, err)
}

// updateDaemonSet Update DaemonSet in specified namespace of specified cluster
// @Tags DaemonSet
// @ID updateDaemonSet
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param daemonset path string true "DaemonSet name"
// @Param body body types.UpdateDaemonSetRequest true "request body"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/daemonsets/{daemonset} [put]
func (r *daemonSetRouter) updateDaemonSet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var body types.UpdateDaemonSetRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("daemonset")
	err := r.backend.UpdateDaemonSet(ctx, cluster, namespace, name, &body)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}

// deleteDaemonSet delete specified DaemonSet
// @Tags DaemonSet
// @ID deleteDaemonSet
// @Param cluster path string true "cluster name"
// @Param namespace path string true "namespace name"
// @Param daemonset path string true "DaemonSet name"
// @Success 200 {object} types.SuccessResponse{apiVersion=string,data=string}
// @Failure 500 {object} types.FailResponse{apiVersion=string,error=types.RespErr}
// @Router /clusters/{cluster}/namespaces/{namespace}/daemonsets/{daemonset} [delete]
func (r *daemonSetRouter) deleteDaemonSet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cluster := c.Param("cluster")
	namespace := c.Param("namespace")
	name := c.Param("daemonset")
	err := r.backend.DeleteDaemonSet(ctx, cluster, namespace, name)
	if err != nil {
		utils.AssembleResponse(c, nil, err)
		return
	}
	utils.AssembleResponse(c, types.Success, err)
}
