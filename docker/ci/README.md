# Canonical CI Toolchain Image

`docker/ci/Dockerfile` provides a single, architecture-aware (`linux/amd64` and `linux/arm64` for Apple Silicon) CI toolchain image used by both local CI (`make ci-local` / `docker-compose.ci.yml`) and GitHub Actions.

## Pinned Versions & Immutable Digests

| Image / Tool | Pinned Version / Digest | Architecture Support |
|---|---|---|
| Go Base Image | `golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f` | Multi-arch (`linux/amd64`, `linux/arm64/v8`) |
| PostgreSQL + PostGIS | `postgis/postgis:16-3.4@sha256:44126d872ac91993766c341e369c539e8196614321765d36a6f1bab0419a5fa5` | `linux/amd64` (`platform: linux/amd64` for Apple Silicon emulation) |
| PgBouncer | `edoburu/pgbouncer:v1.23.1-p3@sha256:377dec3c0e4a66a1077ec043e16a26ed5702a6d954011a7983a1457c2e070b1d` | Multi-arch (`linux/amd64`, `linux/arm64`) |
| Node.js / pnpm | `22.x` / `9.0.0` | Multi-arch |
| sqlc | `v1.31.1` | Multi-arch |
| golangci-lint | `v2.16.0` | Multi-arch |
| oapi-codegen | `v2.8.1` | Multi-arch |
| @redocly/cli | `2.87.0` | Multi-arch |
| openapi-typescript | `7.13.0` | Multi-arch |
| actionlint | `1.7.7` | Multi-arch (`amd64` / `arm64`) |

## Upgrading Versions & Pinning Digests

1. Update the version ARG in `docker/ci/Dockerfile`, `services/backend/Makefile`, and `.github/workflows/*.yml` together.
2. Resolve immutable digests with:
   ```bash
   docker buildx imagetools inspect golang:1.27.5-bookworm
   docker buildx imagetools inspect postgis/postgis:16-3.4
   docker buildx imagetools inspect edoburu/pgbouncer:v1.23.1-p3
   ```
3. Update the `@sha256:<digest>` pin in `docker/ci/Dockerfile`, `docker-compose.ci.yml`, and `.github/workflows/ci.yml`, then run `make ci-build-image && make ci-local`.
