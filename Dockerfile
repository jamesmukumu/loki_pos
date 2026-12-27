FROM node:26-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/public/build ./public/build
RUN CGO_ENABLED=0 go build -trimpath -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/* \
 && groupadd -g 10001 lokipos && useradd -u 10001 -g 10001 -M lokipos
WORKDIR /app
COPY --from=backend /out/app ./app
COPY --from=frontend /src/public ./public
RUN mkdir -p storage/app/private storage/app/public storage/framework storage/logs \
 && chown -R 10001:10001 /app/storage
USER 10001:10001
EXPOSE 6000
ENTRYPOINT ["/app/app"]
