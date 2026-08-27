# calibration-orchestrator__013 Docker 交付说明

基于 Go 实现的实验设备校准运行 Web 服务，一款后端服务，处理设备校准计划、阶段测量和质量复核。

## 项目概览
- 校准运行编排服务供实验室协调员、校准技师和质量复核员离线管理设备校准。它支持登记设备、创建阶段化校准运行、提交测量读数、查看偏差摘要和复核运行结论。
- Go module: `example.com/calibration-orchestrator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/calibration-server
```

## Docker 构建

```bash
./build_benzhi_docker.sh calibration-orchestrator__013-benzhi linux/amd64
docker run --rm -it calibration-orchestrator__013-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18091`
