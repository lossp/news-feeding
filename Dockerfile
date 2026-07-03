FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /out/macro-alert ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -H macro
COPY --from=build /out/macro-alert /app/macro-alert
COPY data/events.sample.json /app/data/events.sample.json
USER macro
ENTRYPOINT ["/app/macro-alert"]
