from golang:1.20 as builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /data
RUN --mount=type=bind,source=./,target=/data,readwrite make && make install

from debian:11.7
COPY --from=builder /go/bin/daka /usr/local/bin/

