package job

import (
	"context"
	"fmt"
	"strings"

	"github.com/yanxinfire/cloud-platform/api/types"

	"github.com/pkg/errors"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (d *JobService) CreateJob(
	ctx context.Context, cluster string, namespace string,
	createJobReq *types.CreateJobRequest) error {
	dBody, err := d.generateK8sJob(createJobReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.BatchV1().Jobs(namespace).
		Create(ctx, dBody, metav1.CreateOptions{})
	return err
}

func (d *JobService) generateK8sJob(
	req *types.CreateJobRequest) (*batchv1.Job, error) {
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
	}
	dSpec := batchv1.JobSpec{
		Selector: &metav1.LabelSelector{
			MatchLabels: appLabels,
		},
		Template: corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{
				Labels: appLabels,
			},
			Spec: corev1.PodSpec{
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
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name: appName,
		},
		Spec: dSpec,
	}, nil
}

func (d *JobService) UpdateJob(ctx context.Context,
	cluster, namespace, name string, updateReq *types.UpdateJobRequest) error {
	dBody, err := d.generateK8sJob(updateReq)
	if err != nil {
		return err
	}
	_, err = d.k8sCli.BatchV1().Jobs(namespace).
		Update(ctx, dBody, metav1.UpdateOptions{})
	return err
}

func (d *JobService) ListJobs(ctx context.Context,
	cluster, namespace string) ([]types.SingleJob, error) {
	var resp []types.SingleJob
	jobs, err := d.k8sCli.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, dep := range jobs.Items {
		singleDep, err := d.getSingleJob(ctx, &dep)
		if err != nil {
			return nil, err
		}
		resp = append(resp, *singleDep)
	}
	return resp, nil
}

func (d *JobService) GetJob(ctx context.Context,
	cluster, namespace, name string) (*types.SingleJob, error) {
	job, err := d.k8sCli.BatchV1().Jobs(namespace).
		Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to get job %s from namespace %s", name, namespace))
	}
	return d.getSingleJob(ctx, job)
}

func (d *JobService) getSingleJob(ctx context.Context, job *batchv1.Job) (*types.SingleJob, error) {
	labelSelector := ""
	name := job.Name
	namespace := job.Namespace
	for k, v := range job.Spec.Selector.MatchLabels {
		labelSelector = labelSelector + k + "=" + v + ","
	}
	labelSelector = strings.TrimSuffix(labelSelector, ",")
	pods, err := d.k8sCli.CoreV1().Pods(namespace).List(
		ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, errors.Wrap(err,
			fmt.Sprintf("failed to list pods of job %s in namespace %s", name, namespace))
	}

	var respPods []types.SinglePod
	var respPodNodes []string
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

	onlyContainer := job.Spec.Template.Spec.Containers[0]
	environments := map[string]string{}
	for _, env := range onlyContainer.Env {
		environments[env.Name] = env.Value
	}
	ports := []int32{}
	for _, p := range onlyContainer.Ports {
		ports = append(ports, p.ContainerPort)
	}

	return &types.SingleJob{
		Cluster:      "MainCluster",
		Name:         job.Name,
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
		HostNetwork:  job.Spec.Template.Spec.HostNetwork,

		// todo job status
		Status: types.Status{},
	}, err
}

func (d *JobService) DeleteJob(ctx context.Context,
	cluster, namespace, name string) error {
	err := d.k8sCli.BatchV1().Jobs(namespace).
		Delete(ctx, name, metav1.DeleteOptions{})
	return err
}
