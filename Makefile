all:daka

.PHONY: daka

daka: 
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 CC=x86_64-linux-musl-gcc CXX=x86_64-linux-musl-g++ go build -ldflags "-s -w" daka
	upx daka

push: daka
	scp daka root@heapfree.com:/root/daka

.PHONY : clean
clean:
	rm -f ./daka


