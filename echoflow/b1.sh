#!/bin/bash

# mac 环境下的编译命令
go build -ldflags "-X main.Version=v0.6 -X 'main.BuildTime=$(date +"%Y-%m-%d %H:%M:%S")'"