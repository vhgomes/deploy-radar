package watcher

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func BuildConfig() (*kubernetes.Clientset, error) {
	var config *rest.Config
	var err error

	config, err = getKubeConfig()
	if err != nil {
		log.Fatal("Failed to get info clster config")
	}

	if config == nil {
		config, err = getKubeConfigFromFile()
		if err != nil {
			log.Fatal("Failed to 	get info clster config from file")
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatal("Failed to create Kubernetes clientset")
	}

	return clientset, nil
}

func getKubeConfig() (*rest.Config, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, err
	}
	return config, nil
}

func getKubeConfigFromFile() (*rest.Config, error) {
	kubeConfig := viper.GetString("KUBECONFIG")

	if kubeConfig == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get user home directory: %w", err)
		}

		kubeConfig = filepath.Join(homeDir, ".kube", "config")
	}

	if kubeConfig == "" {
		return nil, fmt.Errorf("KUBECONFIG path is not set")
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeConfig)
	if err != nil {
		return nil, err
	}

	return config, nil
}
