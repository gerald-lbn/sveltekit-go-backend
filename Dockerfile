FROM oven/bun:latest AS frontend-deps
WORKDIR /app/ui
COPY ui/package.json ui/bun.lock ./
RUN bun ci --omit=dev
COPY ui .
RUN rm ./*.go
RUN bun run build

FROM golang:1.24.7-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY ui/ui.go ./ui/
COPY --from=frontend-deps /app/ui/build ./ui/build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /go-sk .


FROM alpine:latest
WORKDIR /app
COPY --from=backend /go-sk ./
EXPOSE 8080
ENTRYPOINT ["/app/go-sk"]
