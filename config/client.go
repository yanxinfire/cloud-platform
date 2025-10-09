package config

import (
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func initK8sClient(kubeconfigFile string) (*kubernetes.Clientset, error) {
	var config *rest.Config
	_, err := os.Stat(kubeconfigFile)
	if err != nil {
		config, err = rest.InClusterConfig()
	} else {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfigFile)
	}
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(config)
}
