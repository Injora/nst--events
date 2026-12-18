# NST-Events Canonical CI Toolchain Image
# Supports linux/amd64 and linux/arm64 (Apple Silicon).
# Base image pinned by immutable multi-arch manifest-list SHA256 digest:
#   golang:1.27.5-bookworm
FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f

ARG TARGETARCH
ARG NODE_MAJOR=22
ARG PNPM_VERSION=9.0.0
ARG GOLANGCI_LINT_VERSION=2.16.0
ARG SQLC_VERSION=v1.31.1
ARG OAPI_CODEGEN_VERSION=v2.8.1
ARG REDOCLY_VERSION=2.87.0
ARG OPENAPI_TS_VERSION=7.13.0
ARG ACTIONLINT_VERSION=1.7.7

ARG DOCKER_CLI_VERSION=27.5.1

ENV DEBIAN_FRONTEND=noninteractive \
    GOPATH=/go \
    PNPM_HOME=/usr/local/pnpm \
    PATH="/go/bin:/usr/local/go/bin:/usr/local/pnpm:${PATH}"

RUN apt-get update && apt-get install -y --no-install-recommends \
      bash \
      ca-certificates \
      curl \
      git \
      gnupg \
      jq \
      make \
      postgresql-client \
      python3 \
      tar \
      unzip \
    && rm -rf /var/lib/apt/lists/*

# Install pinned Docker CLI binary only (connects to mounted host docker.sock)
RUN ARCH="${TARGETARCH:-$(dpkg --print-architecture)}" \
    && case "${ARCH}" in amd64) DARCH=x86_64 ;; arm64) DARCH=aarch64 ;; *) echo "Unsupported arch: ${ARCH}" && exit 1 ;; esac \
    && curl -fsSL "https://download.docker.com/linux/static/stable/${DARCH}/docker-${DOCKER_CLI_VERSION}.tgz" \
       | tar -xz --strip-components=1 -C /usr/local/bin docker/docker \
    && docker --version

# Install Node.js 22.x and pnpm 9.0.0
RUN curl -fsSL "https://deb.nodesource.com/setup_${NODE_MAJOR}.x" | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/* \
    && npm install -g "pnpm@${PNPM_VERSION}" \
    && pnpm --version

# Install pinned Go tools via Go module proxy
RUN go install "github.com/sqlc-dev/sqlc/cmd/sqlc@${SQLC_VERSION}" \
    && go install "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${OAPI_CODEGEN_VERSION}" \
    && go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v${GOLANGCI_LINT_VERSION}" \
    && golangci-lint --version

# Install pinned actionlint (supports amd64 and arm64)
RUN ARCH="${TARGETARCH:-$(dpkg --print-architecture)}" \
    && curl -fsSL "https://github.com/rhysd/actionlint/releases/download/v${ACTIONLINT_VERSION}/actionlint_${ACTIONLINT_VERSION}_linux_${ARCH}.tar.gz" \
       | tar -xz -C /usr/local/bin actionlint \
    && actionlint --version

# Pre-warm Redocly CLI and openapi-typescript in pnpm dlx cache
RUN pnpm --package="@redocly/cli@${REDOCLY_VERSION}" dlx redocly --version \
    && pnpm --package="openapi-typescript@${OPENAPI_TS_VERSION}" dlx openapi-typescript --version

RUN git config --global --add safe.directory /workspace

WORKDIR /workspace
