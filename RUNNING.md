# Como rodar o DeployRadar

Este documento descreve passo a passo como executar o projeto completo localmente, incluindo banco de dados PostgreSQL e o servidor Go.

## Pré-requisitos

- Go 1.22 instalado
- Docker e Docker Compose instalados
- Acesso ao terminal na raiz do repositório

## 1. Iniciar o PostgreSQL

O projeto já contém um `docker-compose.yml` que define o serviço `postgres`.

Na raiz do projeto, execute:

```bash
docker compose up -d postgres
```

Esse comando sobe o container PostgreSQL em segundo plano.

### Verificar se o Postgres está pronto

```bash
docker compose ps
```

Ou:

```bash
docker compose logs -f postgres
```

O serviço expõe a porta padrão `5432` no host.

## 2. Configurar variáveis de ambiente

A aplicação carrega configuração de um arquivo `.env` se ele existir e também a partir das variáveis de ambiente do sistema.

### Exemplo mínimo de `.env`

Crie um arquivo `.env` na raiz com estes valores:

```env
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable
SERVER_PORT=8080
# Opcional, se quiser usar conexão via kubeconfig local
KUBECONFIG=$HOME/.kube/config
```

### Alternativa: exportar no shell

```bash
export DATABASE_URL="postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable"
export SERVER_PORT=8080
export KUBECONFIG="$HOME/.kube/config"
```

## 3. Aplicar as migrações do banco de dados

O projeto inclui os arquivos de migração SQL em `db/migrations/`.

### Usando `psql`

```bash
psql postgresql://postgres:postgres@localhost:5432/postgres -f db/migrations/create_deployments_table.sql
psql postgresql://postgres:postgres@localhost:5432/postgres -f db/migrations/create_deployments_idx.sql
```

Se preferir, pode executar dentro do container:

```bash
docker compose exec postgres psql -U postgres -d postgres -f /workspace/db/migrations/create_deployments_table.sql
```

> Nota: ajuste o caminho de montagem se você não tiver o diretório `db/migrations` disponível dentro do container.

## 4. Rodar o servidor Go

Com o banco no ar e as variáveis de ambiente definidas, execute:

```bash
go run ./cmd/server
```

O servidor inicia no `SERVER_PORT` configurado (padrão `8080`).

## 5. Verificar que o servidor está funcionando

Acesse no navegador ou via `curl`:

```bash
curl http://localhost:8080/health
```

Esperado: resposta de health check.

## 6. Comportamento do Kubernetes client

O servidor tenta conectar ao Kubernetes usando:

1. `KUBECONFIG` local, se definido
2. `InClusterConfig()` se estiver rodando dentro de um cluster

Se você estiver rodando a aplicação localmente sem `KUBECONFIG`, pode ver um warning no startup, mas o servidor ainda deve iniciar se o banco de dados estiver acessível.

## 7. Opção de usar pgAdmin

O `docker-compose.yml` inclui também um serviço `pgadmin` no profile `tools`.

Para subir o pgAdmin:

```bash
docker compose --profile tools up -d
```

Em seguida acesse:

- `http://localhost:5050`

Credenciais padrão no compose:

- email: `admin@exemplo.com`
- senha: `admin123`

## 8. Comandos úteis

- Subir o banco: `docker compose up -d postgres`
- Subir banco + pgAdmin: `docker compose --profile tools up -d`
- Parar tudo: `docker compose down`
- Rodar servidor: `go run ./cmd/server`

## 9. Dicas de troubleshooting

- Se o servidor não conectar ao Postgres, verifique `DATABASE_URL` e se o container está com status `healthy`.
- Se o servidor logar erro de kubeconfig, verifique `KUBECONFIG` ou execute sem Kubernetes se for apenas o backend.
- Se faltar pacote Go, execute `go mod tidy`.

## 10. Estrutura relevante do projeto

- `cmd/server/main.go` — ponto de entrada do servidor
- `pkg/env-config.go` — leitura de configuração via `viper`
- `db/migrations/` — migrações SQL do banco
- `docker-compose.yml` — definições do ambiente PostgreSQL e pgAdmin
