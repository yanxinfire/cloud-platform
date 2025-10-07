package deployment

import (
	"context"
	"fmt"
	"github.com/yanxinfire/cloud-platform/api/types"
	"strings"

	"github.com/pkg/errors"
	appv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (d *DeploymentService) CreateDeployment(
	ctx context.Context, cluster string, namespace string,
	createDeploymentReq *types.CreateDeploymentRequest) error {
	dBody, err := d.generateK8sDeployment(createDeploymentReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.AppsV1().Deployments(namespace).
		Create(ctx, dBody, metav1.CreateOptions{})
	return err
}

func (d *DeploymentService) generateK8sDeployment(
	req *types.CreateDeploymentRequest) (*appv1.Deployment, error) {
	appName := req.Name
	envs := []corev1.EnvVar{}
	for k, v := range req.Enviroments {
		envs = append(envs, corev1.EnvVar{
			Name:  k,
			Value: v,
		})
	}

	ports := []corev1.ContainerPort{}
	for _, p := range req.Ports {
		ports = append(ports, corev1.ContainerPort{ContainerPort: p})
	}
	//volumeMounts := []corev1.VolumeMount{{
	//	Name:         "",
	//}}
	//
	//volumes := []corev1.Volume{{
	//	Name:         "",
	//	VolumeSource: corev1.VolumeSource{},
	//}}
	appLabels := map[string]string{"app": "deploy-" + appName}
	container := corev1.Container{
		Name:    appName,
		Image:   req.Image,
		Command: req.Commands,
		Args:    req.Arguments,
		Ports:   ports,
		//EnvFrom:                  nil,
		Env: envs,
		Resources: corev1.ResourceRequirements{
			Limits: map[corev1.ResourceName]resource.Quantity{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", req.MaxCpu)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dMi", req.MaxMem)),
			},
			Requests: map[corev1.ResourceName]resource.Quantity{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", req.MinCpu)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dMi", req.MinMem)),
			},
		},
		//VolumeMounts: volumeMounts,
		//LivenessProbe:            nil,
		//ReadinessProbe:           nil,
	}
	dSpec := appv1.DeploymentSpec{
		Replicas: &req.Replicas,
		Selector: &metav1.LabelSelector{
			MatchLabels: appLabels,
		},
		Template: corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{
				Labels: appLabels,
			},
			Spec: corev1.PodSpec{
				//Volumes: volumes,
				Containers: []corev1.Container{
					container,
				},
				//NodeSelector: nil,
				HostNetwork: false,
				//ImagePullSecrets:              nil,
				//Affinity:                      nil,
			},
		},
	}
	return &appv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: appName,
		},
		Spec: dSpec,
	}, nil
}

func (d *DeploymentService) UpdateDeployment(ctx context.Context,
	cluster, namespace, name string, updateReq *types.UpdateDeploymentRequest) error {
	dBody, err := d.generateK8sDeployment(updateReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.AppsV1().Deployments(namespace).
		Update(ctx, dBody, metav1.UpdateOptions{})
	return err
}

func (d *DeploymentService) ListDeployments(ctx context.Context,
	cluster, namespace string) ([]types.SingleDeployment, error) {
	resp := []types.SingleDeployment{}
	deployments, err := d.k8sCli.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, dep := range deployments.Items {
		singleDep, err := d.getSingleDeployment(ctx, &dep)
		if err != nil {
			return nil, err
		}
		resp = append(resp, *singleDep)
	}
	return resp, nil
}

func (d *DeploymentService) GetDeployment(ctx context.Context,
	cluster, namespace, name string) (*types.SingleDeployment, error) {
	deployment, err := d.k8sCli.AppsV1().Deployments(namespace).
		Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to get deployment %s from namespace %s", name, namespace))
	}
	return d.getSingleDeployment(ctx, deployment)
}

func (d *DeploymentService) getSingleDeployment(ctx context.Context, deployment *appv1.Deployment) (*types.SingleDeployment, error) {
	labelSelector := ""
	name := deployment.Name
	namespace := deployment.Namespace
	for k, v := range deployment.Spec.Selector.MatchLabels {
		labelSelector = labelSelector + k + "=" + v + ","
	}
	labelSelector = strings.TrimSuffix(labelSelector, ",")
	pods, err := d.k8sCli.CoreV1().Pods(namespace).List(
		ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to list pods of deployment %s in namespace %s", name, namespace))
	}

	respPods := []types.SinglePod{}
	respPodNodes := []string{}
	ready := 0
	for _, p := range pods.Items {
		respPods = append(respPods, types.SinglePod{
			PodID:    p.Name,
			Status:   string(p.Status.Phase),
			NodeName: p.Spec.NodeName,
		})
		if p.Status.Phase == corev1.PodRunning {
			ready++
		}
		respPodNodes = append(respPodNodes, p.Spec.NodeName)
	}

	onlyContainer := deployment.Spec.Template.Spec.Containers[0]
	environments := map[string]string{}
	for _, env := range onlyContainer.Env {
		environments[env.Name] = env.Value
	}
	ports := []int32{}
	for _, p := range onlyContainer.Ports {
		ports = append(ports, p.ContainerPort)
	}

	replicas := *(deployment.Spec.Replicas)

	return &types.SingleDeployment{
		Cluster:      "MainCluster",
		Name:         deployment.Name,
		Pods:         respPods,
		Nodes:        respPodNodes,
		Replicas:     replicas,
		Image:        onlyContainer.Image,
		MaxCpu:       onlyContainer.Resources.Limits.Cpu().Value(),
		MinCpu:       onlyContainer.Resources.Requests.Cpu().Value(),
		MaxMem:       onlyContainer.Resources.Limits.Memory().Value() / 1024 / 1024,
		MinMem:       onlyContainer.Resources.Requests.Memory().Value() / 1024 / 1024,
		Commands:     onlyContainer.Command,
		Arguments:    onlyContainer.Args,
		Environments: environments,
		Ports:        ports,
		HostNetwork:  deployment.Spec.Template.Spec.HostNetwork,
		Status: types.Status{
			Ready: fmt.Sprintf("%d/%d", ready, replicas),
		},
	}, err
}

func (d *DeploymentService) DeleteDeployment(ctx context.Context,
	cluster, namespace, name string) error {
	err := d.k8sCli.AppsV1().Deployments(namespace).
		Delete(ctx, name, metav1.DeleteOptions{})
	return err
}
