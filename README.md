# Backend & Cloud Practice

A Go task API with a MySQL audit trail. The exercises follow one request from an HTTP handler to a database transaction, then show how to run and check the service in containers.

## Run the API

From the repository root, use Docker Compose v2 with support for `--wait`. Leave port 8081 free. The first build downloads Go dependencies and container images.

```sh
docker compose up --build --wait --wait-timeout 150
curl -i http://127.0.0.1:8081/health
curl -i http://127.0.0.1:8081/ready
```

The API listens on the host loopback interface. MySQL stays on the Compose network. The credentials in [compose.yaml](compose.yaml) are for disposable local data only. This demo has no authentication.

**Try a transaction** with Python 3 and its standard library.

```sh
python3 scripts/smoke.py
```

The script rejects a blank title, creates a task, marks it complete, repeats the update and reads the saved task. The second update should return **409 Conflict**. Each run leaves one completed task. To inspect the corresponding audit row, use the task ID printed in the PATCH path.

```sh
docker compose exec mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" mysql -u "$MYSQL_USER" "$MYSQL_DATABASE" -e "SELECT task_id, old_done, new_done FROM api_task_audit_logs ORDER BY id DESC LIMIT 5"'
```

**Run the package tests** against the same local MySQL instance. The transaction test checks that the repeated update leaves exactly one audit row and cleans up its own task.

```sh
docker compose run --rm --build test
```

**Stop the stack** with `docker compose down`. The named volume keeps tasks across restarts. MySQL loads both [task](02-sql/mysql-task-api-schema.sql) and [audit](02-sql/mysql-task-api-audit.sql) tables on first initialisation only. If startup stalls, inspect `docker compose ps -a` and `docker compose logs api` before changing anything.

## Trace a request

| Request | Behaviour |
| --- | --- |
| `GET /health` | HTTP process is alive, independent of MySQL |
| `GET /ready` | Ping MySQL with a one-second deadline, return 200 or 503 |
| `POST /tasks` | Create a task with `{"title":"Read the logs"}`, return 201 |
| `GET /tasks` | List tasks ordered by ID |
| `GET /tasks/{id}` | Return one task or 404 for a missing ID |
| `PATCH /tasks/{id}/done` | Send `{"done":true}` or `{"done":false}`. A state change and its audit row commit together |

Follow the [routes](01-go/06-database/02-mysql-repository/main.go), [handlers](01-go/06-database/02-mysql-repository/handler.go), [service](01-go/06-database/02-mysql-repository/service.go) and [repository](01-go/06-database/02-mysql-repository/repository.go). In `UpdateDone`, look for the locking read and the rollback path.

## Try a database outage

After the stack is healthy, stop just the local database. Check both endpoints while the API is still running.

```sh
docker compose stop mysql
curl -i http://127.0.0.1:8081/health
curl -i http://127.0.0.1:8081/ready
docker compose up -d --wait mysql
curl -i http://127.0.0.1:8081/ready
```

Expected status codes are **200 → 503 → 200**. Compare the process staying alive with the API's ability to serve database requests. The startup path also pings MySQL, so starting the API from scratch requires a reachable database.

## Explore the exercises

| Area | Entry point |
| --- | --- |
| Go | [Language basics](01-go/01-basics), [CLI tools](01-go/05-cli) and the [earlier in-memory HTTP server](01-go/04-http/03-task-server) |
| SQL | [Query exercises](02-sql) and the [MySQL-backed API](01-go/06-database/02-mysql-repository) |
| Containers | [Root Compose stack](compose.yaml) for this API. The [PostgreSQL exercise](03-docker/compose.yaml) is separate |
| Kubernetes | [Core objects](04-kubernetes/01-core-objects) and the [Nginx deployment](deploy/README.md) run independently of the API |
| CI | [Jenkins](Jenkinsfile) checks Go code and builds the binary. [GitHub Actions](.github/workflows/task-api.yml) runs the Compose integration and HTTP checks on relevant pull requests |

For Go-only development, use the version in [go.mod](go.mod). Leave `MYSQL_DSN` unset for unit tests. Integration tests in other packages expect their own schemas.

```sh
go test ./...
go vet ./...
```

See the [practice guide](docs/task-api-labs.md) for experiments in monitoring, rolling updates and infrastructure checks.
