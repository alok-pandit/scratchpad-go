# scratchpad

Small Go + [Echo v5](https://echo.labstack.com) service.

## Run

```sh
go run .
# custom port
$env:PORT = "3000"; go run .
```

Server defaults to `http://localhost:8080`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api/hello/:name` | Greets the name from the path |
| GET | `/api/hello?name=` | Greets the name from the query string |
| POST | `/api/hello` | Greets `{"name": "..."}` from a JSON body |
| GET | `/api/health` | Health check (`{"status":"ok"}`) |

Names are trimmed, required, and limited to 50 characters. Invalid input returns `400`.

```sh
curl http://localhost:8080/api/hello/alok
curl "http://localhost:8080/api/hello?name=alok"
curl -X POST http://localhost:8080/api/hello -H "Content-Type: application/json" -d '{"name":"alok"}'
```

## Develop

```sh
go test ./...
go vet ./...
```

Live reload with [air](https://github.com/air-verse/air): `air` (config in `.air.toml`).

## Layout

```
main.go              entrypoint
src/initiator.go     wiring: app, routes, port
src/app/app.go       Echo instance + middleware
src/routes/          route registration per domain
src/handlers/        request handlers
src/models/          response/request types
```

## Deploy

`Dockerfile` builds a static binary into a distroless image:

```sh
docker build -t scratchpad .
docker run -p 8080:8080 scratchpad
```

CI runs vet, tests (with race detector) and the build on every push and pull request (`.github/workflows/ci.yml`).
