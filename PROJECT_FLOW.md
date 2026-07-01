# xHashSphere Project Flow

This file summarizes the step-by-step process followed to create the project.

## Phase 1: Project Bootstrap and Config

We created the Go project structure:

```text
cmd/xhashsphere
internal/config
internal/cluster
internal/store
internal/api
```

We initialized the module:

```text
github.com/Shubhamsavani/xHashSphere
```

Then we added the first real concepts:

- `cluster.Node`
- `config.Config`
- environment variable loading
- cluster node parsing
- replication factor validation

At this stage, the app could start, read config, print node details, and exit.

## Phase 2: In-Memory Store

We implemented `MemoryStore` in `internal/store`.

It uses:

```go
map[string]string
sync.RWMutex
```

It supports:

- `Put(key, value)`
- `Get(key)`

This gave each node its own local key-value memory.

## Phase 3: Consistent Hashing

We implemented `Ring` in `internal/cluster/ring.go`.

The ring decides:

```text
Which node owns this key?
Which nodes should store replicas?
```

We used:

- FNV hash
- sorted hash positions
- 100 virtual nodes per real node

This made key ownership deterministic across all nodes.

## Phase 4: Router

We added `Router` in `internal/cluster/router.go`.

The ring knows ownership. The router knows the current node.

The router answers:

- Am I primary for this key?
- Who should receive writes?
- Who should be tried for reads?

This layer made later API code simpler.

## Phase 5: Basic HTTP Server

We implemented the first HTTP API in `internal/api/handler.go`.

Endpoints:

```text
GET /health
GET /nodes
```

Then `main.go` was changed to:

1. Load config
2. Build ring
3. Build router
4. Build memory store
5. Build API handler
6. Start `http.ListenAndServe`

At this point, the program became a real server.

## Phase 6: Local KV API

We added:

```text
PUT /kv/{key}
GET /kv/{key}
```

PUT supports:

- raw string body
- JSON body like `{"value":"..."}`

GET returns:

```json
{"key":"...","value":"...","node":"..."}
```

At this stage, one node could store and retrieve values locally.

## Phase 7: Forwarding

We connected API behavior with the router.

If a request hits the wrong node:

```text
client -> wrong node -> primary node
```

We added:

```text
X-XHashSphere-Forwarded: true
```

This prevents forwarding loops.

After this phase, clients could call any node and the correct primary would handle the key.

## Phase 8: Replication

We added write replication.

When the primary handles a PUT:

1. Primary stores locally.
2. Primary finds write targets.
3. Primary sends replica writes concurrently.
4. Replica nodes store locally.
5. Replica nodes do not forward or replicate again.

We added:

```text
X-XHashSphere-Replica: true
```

This marks internal replica writes.

## Phase 9: Read Fallback

GET now uses read targets:

```text
primary first, then replicas
```

We added:

```text
X-XHashSphere-Read-Target: true
```

This tells a node:

```text
Only check your local store. Do not start another read fallback chain.
```

Now reads can succeed from replicas if the primary misses or fails.

## Phase 10: Dotenv Support

We added:

```text
.env
.env.example
```

Then `config.Load()` was updated to automatically read `.env`.

This made local testing easier:

```bash
go run ./cmd/xhashsphere
```

instead of typing env variables every time.

## Phase 11: Docker Support

We added:

```text
Dockerfile
docker-compose.yml
.dockerignore
```

The Dockerfile builds the Go binary in a Go image, then copies it into a smaller Alpine runtime image.

The Compose file starts three local nodes:

```text
node1 -> host port 8081
node2 -> host port 8082
node3 -> host port 8083
```

Inside Docker, nodes use service names:

```text
http://node1:8081
http://node2:8082
http://node3:8083
```

From the host machine, users call:

```text
http://localhost:8081
http://localhost:8082
http://localhost:8083
```

## Verification

Throughout the project we kept running:

```bash
go test ./...
```

The test suite covers:

- memory store behavior
- consistent hashing
- routing decisions
- health and nodes APIs
- local PUT/GET
- forwarding
- replication
- read fallback
