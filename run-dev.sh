#########################################################################
# File Name: run-dev.sh
# Author: xiezg
# mail: xzghyd2008@hotmail.com
# Created Time: 2023-08-28 10:24:26
# Last modified: 2023-08-29 10:23:40
#########################################################################
#!/bin/bash

docker stop daka-server
docker rm daka-server
docker run -e LD_LIBRARY_PATH="/data/mylog/" -e TZ='Asia/Shanghai' --network daka --name daka-server -it -v `pwd`:/data/ golang:1.20 bash


