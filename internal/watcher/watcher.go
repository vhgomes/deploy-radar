package watcher

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vhgomes/deploy-radar/internal/repository"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func NewDeploymentWatcher(clientset *kubernetes.Clientset, deployRepo repository.Querier) *DeploymentWatcher {
	return &DeploymentWatcher{
		clientset:  clientset,
		deployRepo: deployRepo,
	}
}

func (w *DeploymentWatcher) Watch(ctx context.Context) {
	watcher, err := w.clientset.AppsV1().Deployments("").Watch(ctx, metav1.ListOptions{})
	if err != nil {
		log.Fatalf("Failed to set up deployment watcher: %v", err)
	}

	defer watcher.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping deployment watcher")
			return

		case event, ok := <-watcher.ResultChan():
			if !ok {
				log.Println("Deployment watcher channel closed")
				return
			}

			log.Printf("Received deployment event: %v", event)

			deployment, ok := event.Object.(*appsv1.Deployment)
			if !ok {
				log.Printf("Unexpected event object type: %T", event.Object)
				continue
			}

			switch event.Type {
			case "ADDED":
				image := pgtype.Text{Valid: false}
				if len(deployment.Spec.Template.Spec.Containers) > 0 {
					image.String = deployment.Spec.Template.Spec.Containers[0].Image
					image.Valid = true
				}

				replicasDesired := pgtype.Int4{Valid: false}
				if deployment.Spec.Replicas != nil {
					replicasDesired.Int32 = int32(*deployment.Spec.Replicas)
					replicasDesired.Valid = true
				}

				replicasReady := pgtype.Int4{Int32: deployment.Status.ReadyReplicas, Valid: true}
				replicasUpdated := pgtype.Int4{Int32: deployment.Status.UpdatedReplicas, Valid: true}
				observedGeneration := pgtype.Int8{Int64: int64(deployment.Status.ObservedGeneration), Valid: true}
				resourceVersion := pgtype.Text{String: deployment.ResourceVersion, Valid: deployment.ResourceVersion != ""}

				if err := w.deployRepo.InsertDeploy(ctx, repository.InsertDeployParams{
					K8sUid:             string(deployment.UID),
					Name:               deployment.Name,
					Namespace:          deployment.Namespace,
					Image:              image,
					Status:             "rolling",
					ReplicasDesired:    replicasDesired,
					ReplicasReady:      replicasReady,
					ReplicasUpdated:    replicasUpdated,
					K8sResourceVersion: resourceVersion,
					ObservedGeneration: observedGeneration,
				}); err != nil {
					log.Printf("Failed to add deployment to repository: %v", err)
					continue
				}

				log.Printf("Deployment added: %s/%s", deployment.Namespace, deployment.Name)
			case "MODIFIED":
				// Aqui eu tenho o objeto de deployment que está chegando pelo o watcher
				// com isso eu estou buscando o deploymente no banco de dados para comparar e verificar
				// se houve mudança de status ou se alguma das replicas mudou.
				deploymentDB, err := w.deployRepo.GetDeployByUID(ctx, string(deployment.UID))
				if err != nil {
					log.Printf("Failed to fetch deployment from repository: %v", err)
					continue
				}

				// Aqui eu decidi colocar cada opereção separada para ficar mais claro
				// o que está acontecendo no codigo, mas tem como colocar tudo em uma operação só
				if deploymentDB.Status != deployment.Labels["status"] || deploymentDB.ReplicasReady.Int32 != deployment.Status.ReadyReplicas {
					if err := w.deployRepo.UpdateDeployStatus(ctx, repository.UpdateDeployStatusParams{
						K8sUid: string(deployment.UID),
						Status: deployment.Labels["status"],
					}); err != nil {
						log.Printf("Failed to update deployment status in repository: %v", err)
						continue
					}

					if err := w.deployRepo.UpdateDeployReplicas(ctx, repository.UpdateDeployReplicasParams{
						K8sUid:        string(deployment.UID),
						ReplicasReady: pgtype.Int4{Int32: deployment.Status.ReadyReplicas, Valid: true},
					}); err != nil {
						log.Printf("Failed to update deployment replicas in repository: %v", err)
						continue
					}
				}
				log.Printf("Deployment modified: %s/%s", deployment.Namespace, deployment.Name)

			case "DELETED":
				if err := w.deployRepo.CompleteDeploy(ctx, repository.CompleteDeployParams{
					K8sUid: string(deployment.UID),
				}); err != nil {
					log.Printf("Failed to complete deployment in repository: %v", err)
					continue
				}

				log.Printf("Deployment deleted: %s/%s", deployment.Namespace, deployment.Name)

				continue
			case "ERROR":
				log.Printf("Error event for deployment: %s/%s", deployment.Namespace, deployment.Name)
				continue
			default:
				log.Printf("Unknown event type: %s for deployment: %s/%s", event.Type, deployment.Namespace, deployment.Name)
				continue
			}
		}
	}
}
