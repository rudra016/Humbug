# One image, three binaries. Pick the process with the start command:
#   api:     /app/api
#   worker:  /app/worker
#   migrate: /app/migrate   (Railway pre-deploy command)
# Build from the repo root (one Go module):  docker build -f apps/api/Dockerfile -t humbug-api .
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps/api apps/api
COPY packages packages
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./apps/api/cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./apps/api/cmd/worker \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./apps/api/cmd/migrate

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /app/
EXPOSE 8080
ENTRYPOINT ["/app/api"]
