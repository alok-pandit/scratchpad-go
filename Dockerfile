# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src

# Never let a build rewrite go.mod/go.sum.
ENV GOFLAGS=-mod=readonly

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/server .

# CA certificates for outbound TLS; scratch has none.
FROM alpine:3.25 AS certs
RUN apk --no-cache add ca-certificates

FROM scratch
ARG VERSION=dev
ARG COMMIT=unknown
LABEL org.opencontainers.image.title="scratchpad" \
      org.opencontainers.image.source="https://github.com/alok-pandit/scratchpad" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}"

COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/server /server

# Numeric ID: scratch has no /etc/passwd. Matches distroless' nonroot user.
USER 65532:65532

EXPOSE 8080
ENTRYPOINT ["/server"]
