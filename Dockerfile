FROM golang:1.25.4-trixie AS build

WORKDIR /app

# install deps (but your base image is Debian, so use apt-get)
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates git && \
    rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# build only the main package
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/app ./cmd/api

FROM gcr.io/distroless/static:nonroot

WORKDIR /app

COPY --from=build /app/app /app/app

ENV PORT=6060
ENV DATABASE_TYPE=postgres

EXPOSE 6060

USER nonroot:nonroot

ENTRYPOINT ["/app/app"]
