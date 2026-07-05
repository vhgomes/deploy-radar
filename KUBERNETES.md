# Kubernetes setup para DeployRadar

Este guia descreve como testar o DeployRadar com Kubernetes localmente, sem usar apenas os testes.

## 1. Pré-requisitos

- Docker instalado
- `kubectl` instalado
- `kind` ou `minikube` instalado
- Go 1.22+
- Estar na raiz do repositório

## 2. Subir o PostgreSQL

O projeto já tem um `docker-compose.yml` para PostgreSQL.

```bash
docker compose up -d postgres
```

Verifique se o container está rodando:

```bash
docker compose ps
```

## 3. Criar um cluster Kubernetes local

### Opção 1: `kind`

```bash
kind create cluster
```

### Opção 2: `minikube`

```bash
minikube start
```

## 4. Verificar o cluster

```bash
kubectl config current-context
kubectl get nodes
```

Se esses comandos funcionarem, você tem um cluster local acessível.

## 5. Definir `KUBECONFIG`

O app busca configuração Kubernetes em `KUBECONFIG` ou em `~/.kube/config`.

```bash
export KUBECONFIG="$HOME/.kube/config"
```

Se usar `kind`:

```bash
export KUBECONFIG="$(kind get kubeconfig-path --name kind)"
```

Se usar `minikube`:

```bash
export KUBECONFIG="$(minikube kubeconfig)"
```

## 6. Aplicar manifests do projeto

Use os manifestos em `k8s/` para criar recursos no cluster:

```bash
kubectl apply -f k8s/
```

Isso cria os recursos necessários para o app observar o cluster.

## 6.1 Testar com o código local no cluster

Para que o Kubernetes execute a sua versão local do DeployRadar, não use apenas a imagem remota `ghcr.io/vhgomes/deploy-radar:latest`.

1. Construa a imagem local:

```bash
docker build -t deploy-radar:local .
```

2. Carregue a imagem no cluster:

- Para `kind`:

```bash
kind load docker-image deploy-radar:local
```

- Para `minikube`:

```bash
minikube image load deploy-radar:local
```

3. Atualize `k8s/deployment.yaml` para usar a imagem local:

```yaml
image: deploy-radar:local
```

4. Aplicar novamente os manifests:

```bash
kubectl apply -f k8s/
```

5. Verifique os pods e os logs:

```bash
kubectl get pods
kubectl logs deployment/deploy-radar
```

6. Se quiser testar o aplicativo no cluster com um banco PostgreSQL também no Kubernetes, crie um manifesto separado de Postgres ou use um service existente e atualize `DATABASE_URL` em `k8s/deployment.yaml`.

## 7. Configurar a aplicação

Crie um arquivo `.env` na raiz com pelo menos:

```env
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable
SERVER_PORT=8080
KUBECONFIG=$HOME/.kube/config
```

Se você já tiver `POSTGRES_USER`, `POSTGRES_PASSWORD` e `POSTGRES_DB` no `.env`, a aplicação também aceita esses valores.

## 8. Aplicar migrações

```bash
make migrate
```

Ou manualmente:

```bash
psql "postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable" -f db/migrations/create_deployments_table.sql
psql "postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable" -f db/migrations/create_deployments_idx.sql
```

## 9. Rodar o servidor

```bash
go run ./cmd/server
```

## 10. Verificar o funcionamento

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

Se o Kubernetes estiver configurado corretamente, o `ready` deve retornar status `Ready`.

## 11. Se quiser testar apenas o backend local

O servidor também pode rodar sem Kubernetes local. Nesse caso, o `/health` deve funcionar e `/ready` pode indicar que o cliente Kubernetes não está configurado.

## 12. Dicas rápidas

- Se `kubectl` não acessar o cluster, confirme o contexto e o arquivo `KUBECONFIG`
- Se o app tiver problema no DB, revise `DATABASE_URL` ou as variáveis `DB_*`
- Se o cluster estiver ativo, `kubectl get deployments --all-namespaces` deve mostrar recursos

---

Esse arquivo serve como um guia passo a passo para executar o DeployRadar com Kubernetes localmente.
