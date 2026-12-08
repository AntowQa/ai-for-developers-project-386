FROM node:24.14.0-alpine AS web
WORKDIR /src
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26.1-alpine AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM postgres:18-alpine
COPY --from=web /src/dist/ /app/web/
COPY --from=api /out/api /app/api
COPY scripts/start-container.sh /app/start-container.sh
USER postgres
ENV PORT=8080 WEB_ROOT=/app/web
EXPOSE 8080
ENTRYPOINT ["sh", "/app/start-container.sh"]
