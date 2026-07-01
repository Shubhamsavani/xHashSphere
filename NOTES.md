# xHashSphere Notes

## What This Project Is

xHashSphere is a mini distributed key-value store in Go.

A key-value store saves data like this:

```text
name -> shubham
city -> mumbai
language -> go
```

Distributed means multiple server processes can run together as a cluster:

```text
node1 -> localhost:8081
node2 -> localhost:8082
node3 -> localhost:8083
```

The client can call any node, but the system decides which node should own the key.

## Why This Project

This project teaches important backend and distributed-system ideas in a small scope:

- Go project structure
- HTTP APIs
- environment-based config
- thread-safe in-memory storage
- consistent hashing
- request forwarding
- replication
- read fallback
- goroutines and channels
- unit testing

It avoids heavy production topics like Raft, persistence, authentication, TLS, service discovery, and dynamic membership.

## Main Idea

Every node runs the same binary.

The only thing that changes per node is config:

```text
NODE_ID
ADDR
PUBLIC_URL
```

All nodes receive the same `CLUSTER_NODES` list, so all nodes can independently calculate:

```text
Which node owns this key?
Which nodes are replicas?
```

## Important Files

```text
cmd/xhashsphere/main.go
```

Program starts here.

```text
internal/config/config.go
```

Loads `.env` and environment variables.

```text
internal/store/memory.go
```

Stores key-value data in memory.

```text
internal/cluster/ring.go
```

Consistent hashing logic.

```text
internal/cluster/router.go
```

Routing decisions for the current node.

```text
internal/api/handler.go
```

HTTP API logic.

```text
Dockerfile
```

Builds a container image for the app.

```text
docker-compose.yml
```

Runs a three-node local cluster with Docker.

## Startup Flow

When the app starts, execution begins in:

```text
cmd/xhashsphere/main.go
```

Flow:

```text
main.go
  -> config.Load()
  -> cluster.NewRing(cfg.Nodes)
  -> cluster.NewRouter(cfg.NodeID, ring, cfg.ReplicationFactor)
  -> store.NewMemoryStore()
  -> api.NewHandler(cfg, router, memoryStore)
  -> http.ListenAndServe(cfg.Addr, handler.Routes())
```

Meaning:

1. Load config.
2. Build the hash ring.
3. Build the router.
4. Create local memory.
5. Create HTTP routes.
6. Start listening for requests.

## Request Flow: Health

Request:

```text
GET /health
```

Flow:

```text
HTTP server
  -> Handler.Routes()
  -> handleHealth()
  -> writeJSON()
```

Response:

```json
{"node":"node1","status":"ok"}
```

## Request Flow: Nodes

Request:

```text
GET /nodes
```

Flow:

```text
HTTP server
  -> Handler.Routes()
  -> handleNodes()
  -> selfNode()
  -> writeJSON()
```

Response includes:

- current node
- all cluster nodes
- replication factor

## Request Flow: PUT

Request:

```text
PUT /kv/name
```

Flow:

```text
HTTP server
  -> Handler.Routes()
  -> handleKV()
  -> router.IsPrimary("name")
```

If current node is not primary:

```text
handleKV()
  -> forwardToPrimary()
  -> primary node /kv/name
```

If current node is primary:

```text
handleKV()
  -> handleKVPut()
  -> parseValue()
  -> store.Put()
  -> replicatePut()
  -> sendReplicaPut() to replica nodes
  -> writeJSON()
```

Replica writes include:

```text
X-XHashSphere-Replica: true
```

That tells the replica:

```text
Store locally, but do not replicate again.
```

## Request Flow: GET

Request:

```text
GET /kv/name
```

Flow:

```text
HTTP server
  -> Handler.Routes()
  -> handleKV()
  -> handleKVGetWithFallback()
  -> router.ReadTargets("name")
```

The read targets are:

```text
primary first, then replicas
```

For each target:

- If target is current node, check local store.
- If target is another node, send internal GET.

Internal read requests include:

```text
X-XHashSphere-Read-Target: true
```

That tells the node:

```text
Only check your local store.
Do not start another fallback chain.
```

## Consistent Hashing

Consistent hashing maps a key to a node.

Example:

```text
hash("name") -> number
```

Nodes also become numbers on a ring:

```text
node1#0 -> number
node1#1 -> number
node2#0 -> number
node3#0 -> number
```

The key belongs to the first node clockwise from the key hash.

We use 100 virtual nodes per real node to make distribution smoother.

## Replication Factor

Replication factor controls how many nodes should store a key.

With:

```text
REPLICATION_FACTOR=2
```

Each key is stored on:

```text
primary node + 1 replica node
```

## Example With 3 Nodes and Replication Factor 2

Cluster:

```text
node1 -> http://localhost:8081
node2 -> http://localhost:8082
node3 -> http://localhost:8083
```

In Docker Compose, the same cluster uses internal service names:

```text
node1 -> http://node1:8081
node2 -> http://node2:8082
node3 -> http://node3:8083
```

Your laptop still calls:

```text
localhost:8081
localhost:8082
localhost:8083
```

Config:

```text
REPLICATION_FACTOR=2
```

Suppose consistent hashing decides:

```text
key "name" primary = node2
replica = node3
```

### PUT Example

Client sends:

```bash
curl -X PUT http://localhost:8081/kv/name -d 'shubham'
```

Step by step:

```text
1. Request reaches node1.
2. node1 asks router: am I primary for "name"?
3. router says no, node2 is primary.
4. node1 forwards PUT to node2.
5. node2 stores name=shubham locally.
6. node2 asks router for write targets.
7. write targets are node2 and node3.
8. node2 sends replica PUT to node3.
9. node3 stores name=shubham locally.
10. client gets response from node2 through node1.
```

Final data:

```text
node1: no copy
node2: name -> shubham
node3: name -> shubham
```

### GET Example

Client sends:

```bash
curl http://localhost:8081/kv/name
```

Step by step:

```text
1. Request reaches node1.
2. node1 asks router for read targets.
3. read targets are node2, then node3.
4. node1 asks node2 for local value.
5. If node2 has it, node2 returns it.
6. If node2 fails or misses, node1 asks node3.
7. If node3 has it, node3 returns it.
8. If all targets miss, client gets 404.
```

## Internal Headers

```text
X-XHashSphere-Forwarded: true
```

Used when a non-primary forwards a request to the primary.

```text
X-XHashSphere-Replica: true
```

Used when primary sends a write to a replica.

```text
X-XHashSphere-Read-Target: true
```

Used when checking a node as part of read fallback.

## Current Limitations

- Data is not persisted.
- Restarting a node loses its memory.
- Replica failures are logged but do not fail the original PUT.
- No automatic repair if a replica misses a write.
- No dynamic node join/leave.
- No leader election or consensus.
- No authentication or encryption.

These limitations are acceptable for this learning-focused MVP.
