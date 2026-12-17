FROM golang:1.27-alpine AS builder

WORKDIR /src
RUN apk add --no-cache make git gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN make build

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && addgroup -S micro \
    && adduser -S -G micro -h /home/micro micro

COPY --from=builder /src/micro /usr/local/bin/micro

USER micro
WORKDIR /home/micro

ENTRYPOINT ["/usr/local/bin/micro"]
