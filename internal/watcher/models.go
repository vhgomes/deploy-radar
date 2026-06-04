package watcher

import (
	"github.com/vhgomes/deploy-radar/internal/repository"
	"k8s.io/client-go/kubernetes"
)

type DeploymentWatcher struct {
	clientset  *kubernetes.Clientset
	deployRepo repository.Querier
}
