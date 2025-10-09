package daemonset

import (
	"context"
	"fmt"
	"strings"

	"github.com/yanxinfire/cloud-platform/api/types"

	"github.com/pkg/errors"
	appv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (d *DaemonSetService) CreateDaemonSet(
	ctx context.Context, cluster string, namespace string,
	createDaemonSetReq *types.CreateDaemonSetRequest) error {
	dBody, err := d.generateK8sDaemonSet(createDaemonSetReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.AppsV1().DaemonSets(namespace).
		Create(ctx, dBody, metav1.CreateOptions{})
	return err
}

func (d *DaemonSetService) generateK8sDaemonSet(
	req *types.CreateDaemonSetRequest) (*appv1.DaemonSet, error) {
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
	dSpec := appv1.DaemonSetSpec{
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
	return &appv1.DaemonSet{
		ObjectMeta: metav1.ObjectMeta{
			Name: appName,
		},
		Spec: dSpec,
	}, nil
}

func (d *DaemonSetService) UpdateDaemonSet(ctx context.Context,
	cluster, namespace, name string, updateReq *types.UpdateDaemonSetRequest) error {
	dBody, err := d.generateK8sDaemonSet(updateReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.AppsV1().DaemonSets(namespace).
		Update(ctx, dBody, metav1.UpdateOptions{})
	return err
}

func (d *DaemonSetService) ListDaemonSets(ctx context.Context,
	cluster, namespace string) ([]types.SingleDaemonSet, error) {
	resp := []types.SingleDaemonSet{}
	daemonSets, err := d.k8sCli.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, dep := range daemonSets.Items {
		singleDep, err := d.getSingleDaemonSet(ctx, &dep)
		if err != nil {
			return nil, err
		}
		resp = append(resp, *singleDep)
	}
	return resp, nil
}

func (d *DaemonSetService) GetDaemonSet(ctx context.Context,
	cluster, namespace, name string) (*types.SingleDaemonSet, error) {
	daemonSet, err := d.k8sCli.AppsV1().DaemonSets(namespace).
		Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to get daemonSet %s from namespace %s", name, namespace))
	}
	return d.getSingleDaemonSet(ctx, daemonSet)
}

func (d *DaemonSetService) getSingleDaemonSet(ctx context.Context, daemonSet *appv1.DaemonSet) (*types.SingleDaemonSet, error) {
	labelSelector := ""
	name := daemonSet.Name
	namespace := daemonSet.Namespace
	for k, v := range daemonSet.Spec.Selector.MatchLabels {
		labelSelector = labelSelector + k + "=" + v + ","
	}
	labelSelector = strings.TrimSuffix(labelSelector, ",")
	pods, err := d.k8sCli.CoreV1().Pods(namespace).List(
		ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to list pods of daemonSet %s in namespace %s", name, namespace))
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

	onlyContainer := daemonSet.Spec.Template.Spec.Containers[0]
	environments := map[string]string{}
	for _, env := range onlyContainer.Env {
		environments[env.Name] = env.Value
	}
	ports := []int32{}
	for _, p := range onlyContainer.Ports {
		ports = append(ports, p.ContainerPort)
	}

	return &types.SingleDaemonSet{
		Cluster:      "MainCluster",
		Name:         daemonSet.Name,
		Pods:         respPods,
		Nodes:        respPodNodes,
		Image:        onlyContainer.Image,
		MaxCpu:       onlyContainer.Resources.Limits.Cpu().Value(),
		MinCpu:       onlyContainer.Resources.Requests.Cpu().Value(),
		MaxMem:       onlyContainer.Resources.Limits.Memory().Value() / 1024 / 1024,
		MinMem:       onlyContainer.Resources.Requests.Memory().Value() / 1024 / 1024,
		Commands:     onlyContainer.Command,
		Arguments:    onlyContainer.Args,
		Environments: environments,
		Ports:        ports,
		HostNetwork:  daemonSet.Spec.Template.Spec.HostNetwork,
		Status: types.Status{
			Ready: fmt.Sprintf("%d/%d", ready, len(respPodNodes)),
		},
	}, err
}

func (d *DaemonSetService) DeleteDaemonSet(ctx context.Context,
	cluster, namespace, name string) error {
	err := d.k8sCli.AppsV1().DaemonSets(namespace).
		Delete(ctx, name, metav1.DeleteOptions{})
	return err
}
