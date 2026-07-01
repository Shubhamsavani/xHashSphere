# xHashSphere

xHashSphere is a small distributed key-value store written in Go. It exposes REST APIs for storing and reading string values across a local multi-node cluster.

The project is intentionally beginner-friendly and MVP-sized. It uses in-memory storage, consistent hashing for key ownership, request forwarding to the primary node, replication to backup nodes, and read fallback from primary to replicas.

## Features

- Go standard library only
- REST APIs:
  - `PUT /kv/{key}`
  - `GET /kv/{key}`
  - `GET /health`
  - `GET /nodes`
- `.env` based local config
- Docker and Docker Compose support
- Multiple local nodes on different ports
- Consistent hashing with virtual nodes
- Configurable replication factor, default `2`
- Wrong-node request forwarding to the primary
- Primary-to-replica write replication
- Read fallback from primary to replicas
- In-memory storage only
- Unit tests for store, hashing, routing, and API behavior

## Requirements

- Go installed for local development
- Docker installed for containerized runs
- This project currently uses:

```bash
/usr/local/go/bin/go version
```

If `go` is not available directly in your terminal, run:

```bash
export PATH="/usr/local/go/bin:$PATH"
```

## Project Structure

```text
cmd/xhashsphere/main.go        # Program entrypoint
internal/config/config.go      # .env/env loading and validation
internal/cluster/node.go       # Node model
internal/cluster/ring.go       # Consistent hashing
internal/cluster/router.go     # Routing decisions
internal/store/memory.go       # Thread-safe in-memory store
internal/api/handler.go        # HTTP API handlers
Dockerfile                     # Container image build
docker-compose.yml             # Three-node local Docker cluster
```

## Environment

The app reads `.env` automatically on startup.

Example `.env`:

```env
NODE_ID=node1
ADDR=:8081
PUBLIC_URL=http://localhost:8081
CLUSTER_NODES=node1=http://localhost:8081,node2=http://localhost:8082,node3=http://localhost:8083
REPLICATION_FACTOR=2
```

`.env.example` is the shareable template. `.env` is for local machine settings and is ignored by Git.

## Run One Node

From the project root:

```bash
export PATH="/usr/local/go/bin:$PATH"
go run ./cmd/xhashsphere
```

Then test:

```bash
curl http://localhost:8081/health
curl http://localhost:8081/nodes
```

## Run Three Local Nodes

Open three terminals.

Terminal 1:

```bash
NODE_ID=node1 ADDR=:8081 PUBLIC_URL=http://localhost:8081 \
CLUSTER_NODES=node1=http://localhost:8081,node2=http://localhost:8082,node3=http://localhost:8083 \
REPLICATION_FACTOR=2 \
go run ./cmd/xhashsphere
```

Terminal 2:

```bash
NODE_ID=node2 ADDR=:8082 PUBLIC_URL=http://localhost:8082 \
CLUSTER_NODES=node1=http://localhost:8081,node2=http://localhost:8082,node3=http://localhost:8083 \
REPLICATION_FACTOR=2 \
go run ./cmd/xhashsphere
```

Terminal 3:

```bash
NODE_ID=node3 ADDR=:8083 PUBLIC_URL=http://localhost:8083 \
CLUSTER_NODES=node1=http://localhost:8081,node2=http://localhost:8082,node3=http://localhost:8083 \
REPLICATION_FACTOR=2 \
go run ./cmd/xhashsphere
```

For single-node daily testing, use `.env`. For multi-node testing, inline env variables are easiest because each terminal needs a different `NODE_ID`, `ADDR`, and `PUBLIC_URL`.

## Run With Docker Compose

Build and start a three-node cluster:

```bash
docker compose up --build
```

In another terminal:

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
```

Test a write through one node and a read through another:

```bash
curl -X PUT http://localhost:8081/kv/name -d 'shubham'
curl http://localhost:8082/kv/name
```

Stop the cluster:

```bash
docker compose down
```

Important Docker networking detail:

- From your laptop, call `localhost:8081`, `localhost:8082`, and `localhost:8083`.
- Inside Docker, nodes call each other by service name: `node1`, `node2`, `node3`.

## API Examples

Health:

```bash
curl http://localhost:8081/health
```

Nodes:

```bash
curl http://localhost:8081/nodes
```

Put raw value:

```bash
curl -X PUT http://localhost:8081/kv/name -d 'shubham'
```

Put JSON value:

```bash
curl -X PUT http://localhost:8081/kv/city \
  -H 'Content-Type: application/json' \
  -d '{"value":"mumbai"}'
```

Get value:

```bash
curl http://localhost:8082/kv/name
```

You can call any node. If the node is not the primary owner for that key, it forwards the request internally.

## Run Tests

```bash
env GOCACHE=/Users/subhamsavani/Workspace/HashSphere/.gocache go test ./...
```

Or, if `go` is not on PATH:

```bash
env GOCACHE=/Users/subhamsavani/Workspace/HashSphere/.gocache /usr/local/go/bin/go test ./...
```

Run tests inside Docker:

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.26-alpine go test ./...
```

## Current Limitations

- In-memory only; data disappears when a process stops.
- No authentication.
- No TLS.
- No persistent disk storage.
- No dynamic cluster membership.
- No consensus protocol.

## Next Good Steps

- Add more integration testing for real 3-node behavior.
- Add persistent storage option.
- Add graceful shutdown.
