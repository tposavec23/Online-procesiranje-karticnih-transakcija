# syntax=docker/dockerfile:1

# One Dockerfile for all five Go services, because they are all built the same way.
# - compose.yaml tells it which one to build (SERVICE=account, ...).
# - Docker gets the whole backend/ folder, because every service also uses the shared code in libs/.
# - It has two stages: the first one compiles the program, the second one keeps only the program.
#   The final image is small, has no source code or tools, and runs as an ordinary user, not root.

# Keep the same Go version as in the services' go.mod files (an older one cannot build them).
FROM golang:1.27.3-alpine AS build

# SERVICE has to be declared again in every stage that uses it.
ARG SERVICE
WORKDIR /src/services/${SERVICE}

# - The code is only lent to this step, not copied, so it does not end up in the final image.
# - CGO_ENABLED=0 makes a self-contained program that needs nothing else from the system,
#   since the final image has almost nothing in it.
# - go build names the program after the service (account, transaction, ...).
RUN --mount=type=bind,target=/src \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /out/ ./...

# The final image has only the program and a few system files, no shell,
# so a service is checked through its logs (docker compose logs).
FROM gcr.io/distroless/static-debian13:nonroot
ARG SERVICE

# Always named /service, because the start command below cannot use ${SERVICE}.
COPY --from=build /out/${SERVICE} /service
USER nonroot:nonroot
ENTRYPOINT ["/service"]
