FROM node:24-alpine3.24 AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine3.24 AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/cmd ./cmd
COPY backend/internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/riso-clube ./cmd/api

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /usr/share/zoneinfo/America/Sao_Paulo /etc/localtime
COPY --from=build /out/riso-clube /riso-clube
COPY --from=web /web/dist/ /web/
ENV FRONTEND_DIR=/web
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/riso-clube"]
