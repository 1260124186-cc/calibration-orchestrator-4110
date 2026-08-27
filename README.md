# Calibration Orchestrator

实验设备校准编排服务供实验管理员、质量复核员和维护工程师协作处理设备校准、复核和维护计划。它使用内存存储，便于本地启动和测试。

## 目录

- `cmd/calibctl`：HTTP 服务入口。
- `internal/domain`：设备、校准、维护和活动领域规则。
- `internal/store`：并发安全的内存存储。
- `internal/service`：校准提交和复核用例。
- `internal/workflow`：维护派发流程。
- `internal/report`：状态与活动报告。

## 运行

```sh
go run ./cmd/calibctl serve --addr 127.0.0.1:18096
curl http://127.0.0.1:18096/healthz
```

构建与测试：`go build ./...`、`go test ./...`。服务没有必需环境变量；启动时会加载三个演示设备和一条待派发维护计划。
