ARG GOBASE=asia-southeast1-docker.pkg.dev/cloud-management-robowealth/build-utils/golang:1.26.3-alpine
FROM ${GOBASE} AS dependencies

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o ./bin/api ./cmd/api

FROM alpine:3.20.1

RUN apk update && apk add --no-cache curl tzdata

ENV TZ=Asia/Bangkok

COPY --from=dependencies /app/bin /app/bin

RUN adduser --disabled-password -u 1001 go && chown -R go:go /app

USER go

WORKDIR /app

EXPOSE 8080