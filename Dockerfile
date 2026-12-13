# Stage 1: Build Vue 3 + Tailwind CSS SPA
FROM node:22-alpine AS frontend-build
WORKDIR /frontend
COPY frontend/package.json ./
RUN npm install --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Stage 2: Test & Build Go Gin binary
FROM golang:1.24-alpine AS backend-build
WORKDIR /backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go test ./...
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /hub ./cmd/hub

# Stage 3: Minimal non-root runtime
FROM alpine:3.21
RUN adduser -D -u 10001 -g 10001 hub && mkdir -p /data && chown 10001:10001 /data
WORKDIR /app
COPY --from=backend-build /hub /app/hub
COPY --from=frontend-build /frontend/dist /app/static
ENV PORT=8080 \
    STATIC_DIR=/app/static \
    HUB_DB_PATH=/data/hub.db \
    GIN_MODE=release
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app/hub"]
