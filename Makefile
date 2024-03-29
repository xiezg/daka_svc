all:build

#-s 标志告诉链接器去掉可执行文件中的符号表信息，从而减小文件大小；
#-w 标志告诉链接器去掉 DWARF 调试信息，也可以减小文件大小。
#因此，使用 -ldflags "-s -w" 的作用是去掉可执行文件中的调试信息和符号表信息，以减少文件大小，并加快执行速度

IMAGE_TAG="v0.0.1-beta.2"

build: 
	CGO_ENABLED=1 go build -ldflags "-s -w" daka

.PHONY : clean
clean:
	rm -f ./daka

.PHONY : install 
install: build
	go install

.PHONY: image 
image: 
	docker build -t daka-server:${IMAGE_TAG} .
	docker save daka-server:${IMAGE_TAG} -o daka-server.image

.PHONY: reimage
#强制删除所有 build cache
reimage:
	docker builder prune -af
	docker build -t daka-server:${IMAGE_TAG} .
	docker save daka-server:${IMAGE_TAG} -o daka-server.image

