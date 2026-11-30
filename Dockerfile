#
# STAGE 1: build static web files
#
# the result is the same for every platform, build it once
FROM --platform=$BUILDPLATFORM node:20-bookworm-slim AS frontend
WORKDIR /src

#
# install dependencies
COPY client/package*.json client/.npmrc ./
RUN npm install

#
# build client
COPY client/ .
RUN npm run build

#
# STAGE 2: build executable binary
#
# runs on the build machine and cross compiles, also for ARM: emulating the Go
# compiler takes half an hour. No cgo, so nothing of the target is needed.
FROM --platform=$BUILDPLATFORM golang:1.24-bookworm AS builder
WORKDIR /app

#
# dependencies, downloaded again only when they change
COPY go.mod go.sum ./
RUN go mod download

#
# build server, from its sources only: client changes do not rebuild it
COPY neko.go ./
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
ARG TARGETOS TARGETARCH TARGETVARIANT
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -ldflags="-s -w" -o bin/neko_rooms cmd/neko_rooms/main.go

#
# STAGE 3: build a small image
#
# alpine rather than scratch: CA certificates for HTTPS (Discord), and the
# ssh client for docker engines reached over ssh://
FROM alpine:3.20
RUN apk add --no-cache ca-certificates openssh-client tzdata
COPY --from=builder /app/bin/neko_rooms /app/bin/neko_rooms
COPY --from=frontend /src/dist/ /var/www

ENV NEKO_ROOMS_BIND=:8080
ENV NEKO_ROOMS_ADMIN_STATIC=/var/www
# database with users, sessions, branding & settings
ENV NEKO_ROOMS_DATA_DIR=/data
VOLUME /data

EXPOSE 8080

ENTRYPOINT [ "/app/bin/neko_rooms" ]
CMD [ "serve" ]
