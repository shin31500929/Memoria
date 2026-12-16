# Memoria: フロントエンド（Vite）とAPI（Go）を1つのコンテナで配信する。
# 同一オリジンで動かすため、CookieやCORSの設定が不要になる。

# ---- frontend ----
FROM node:22-alpine AS web
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY index.html vite.config.ts tsconfig*.json ./
COPY public ./public
COPY src ./src
RUN npm run build

# ---- backend ----
FROM golang:1-alpine AS api
WORKDIR /src
ENV GOTOOLCHAIN=auto
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/memoria-api ./cmd/api

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=api /out/memoria-api /app/memoria-api
COPY --from=web /app/dist /app/dist
ENV GIN_MODE=release \
    STATIC_DIR=/app/dist \
    AUTO_MIGRATE=true \
    PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/memoria-api"]
