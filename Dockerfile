FROM golang:1.25.4-trixie AS build

WORKDIR /app

RUN apk add --no-cache ca-certificates git && \
    apk --no-cache upgrade

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/app ./...

FROM gcr.io/distroless/static:nonroot

WORKDIR /app

COPY --from=build /app/app /app/app

ENV PORT=6060
ENV DATABASE_TYPE=postgres

EXPOSE 6060

USER nonroot:nonroot

ENTRYPOINT ["/app/app"]