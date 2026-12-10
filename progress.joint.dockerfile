# syntax=docker/dockerfile:1
FROM golang:1.26.4-bookworm AS builder
WORKDIR /src

ENV GOPRIVATE=github.com/diekinari/lessons/api/lessonspb
RUN apt-get update \
    && apt-get install -y --no-install-recommends git openssh-client \
    && rm -rf /var/lib/apt/lists/* \
    && git config --global url."ssh://git@github.com/diekinari/lessons".insteadOf https://github.com/diekinari/lessons

COPY go.mod go.sum ./
RUN --mount=type=ssh,required=true \
    --mount=type=secret,id=github_known_hosts,required=true \
    GIT_SSH_COMMAND="ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=/run/secrets/github_known_hosts" \
    go mod download
COPY cmd ./cmd
COPY docs ./docs
COPY internal ./internal
RUN --network=none CGO_ENABLED=0 go build -mod=readonly -o /out/progress ./cmd/learning_progress

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /out/progress /app/progress
ENTRYPOINT ["/app/progress"]
