# calibration-orchestrator-4110 Docker 交付说明

基于 Go 实现的实验设备校准编排 Web 服务，处理实验设备校准记录、复核状态转换和维护计划派发。

## 项目概览
- 实验设备校准编排服务供实验管理员、质量复核员和维护工程师协作处理设备校准、复核和维护计划。它使用内存存储，便于本地启动和测试。
- Go module: `calibration-orchestrator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/calibctl
```

## Docker 构建

```bash
./build_benzhi_docker.sh calibration-orchestrator-4110-benzhi linux/amd64
docker run --rm -it calibration-orchestrator-4110-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18096`
