Task Queue Service
- Run: docker compose up
- Endpoints: POST /tasks, GET /tasks/{id}
- Workers: configurable pool size
- DB: Postgres + Redis for queue
- Tests: go test ./... + integration with Testcontainers
