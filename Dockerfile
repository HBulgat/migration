# All-in-One Dockerfile for PaaS one-click deployment (Zeabur / Render / Railway)
# Bundles React Admin UI + Go migration-server (Admin API + SDK API + Diff + Remote MCP) into one ~25MB image.

FROM node:20-alpine AS ui-builder
WORKDIR /ui
RUN corepack enable && corepack prepare pnpm@latest --activate
COPY migration-admin-ui/package.json migration-admin-ui/pnpm-lock.yaml migration-admin-ui/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY migration-admin-ui/ ./
RUN pnpm run build

FROM golang:1.23-alpine AS server-builder
WORKDIR /server
COPY migration-server/go.mod migration-server/go.sum ./
RUN go mod download
COPY migration-server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/migration-server .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=server-builder /out/migration-server /app/migration-server
COPY --from=ui-builder /ui/dist /app/web

ENV MIGRATION_MODE=all \
    MIGRATION_STATIC_DIR=/app/web \
    PORT=8080

EXPOSE 8080
ENTRYPOINT ["/app/migration-server"]
