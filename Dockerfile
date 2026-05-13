FROM golang:alpine AS builder

RUN mkdir -p /go/src
ADD . /go/src

#Build Source
WORKDIR /go/src

RUN apk add --no-cache --update; \
    apk add git openssh; \
    apk add tzdata; \
    mkdir -p /root/.ssh; \
    chmod 600 /root/.ssh; \
    echo "${SSH_PRIVATE_KEY}" | tr ',' '\n' > /root/.ssh/id_rsa; \
    chmod 600 /root/.ssh/id_rsa

#Build executor
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o main-app main.go

#Final Build Image
FROM alpine:latest
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /go/src/main-app /app/main-app
COPY --from=builder /go/src/external/app/tdn-xls.jar /app/tdn-xls.jar

RUN  apk update \
    && apk upgrade \
    && apk add ca-certificates \
    && update-ca-certificates \
    && apk add --update coreutils && rm -rf /var/cache/apk/*   \ 
    && apk add --update openjdk17 tzdata curl unzip bash \
    && apk add --no-cache nss \
    && rm -rf /var/cache/apk/*

ARG TAG_APP
LABEL app_name="retail-pos-be"
LABEL latest_version="${TAG_APP}"
RUN echo "latest_version ${TAG_APP}"

WORKDIR /app

RUN mkdir params; \
    mkdir -p file/temp; \
    mkdir -p file/rbac; \
    mkdir -p file/storage

COPY ./migrations/sql/ migrations/sql

ENTRYPOINT ["/app/main-app"]
