all:daka

.PHONY: daka

daka: 
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" daka

push: daka
	scp daka root@heapfree.com:/root/daka

.PHONY : clean
clean:
	rm -f ./daka


