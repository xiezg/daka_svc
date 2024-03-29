from golang:1.22.1-bullseye as builder
#ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /data
RUN --mount=type=cache,target=/go/pkg/mod/ --mount=type=bind,source=./,target=/data,readwrite make install

from debian:bullseye-slim
COPY --from=builder /go/bin/daka /usr/local/bin/

