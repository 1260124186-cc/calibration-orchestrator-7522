# 校准运行编排服务

校准运行编排服务供实验室协调员、校准技师和质量复核员离线管理设备校准。它支持登记设备、创建阶段化校准运行、提交测量读数、查看偏差摘要和复核运行结论。

## 目录

- `cmd/calibration-server`：HTTP 服务入口。
- `internal/domain`：设备、运行、测量与复核规则。
- `internal/engine`：跨实体的校准编排与状态转换。
- `internal/store`：并发安全的内存仓储和时间线。
- `internal/httpapi`：JSON HTTP 路由与请求编解码。

## 运行

```bash
go run ./cmd/calibration-server
curl http://127.0.0.1:18091/healthz
```

默认监听 `127.0.0.1:18091`，可通过 `CALIBRATION_ADDR` 覆盖。

## 构建与测试

```bash
go build ./...
go test ./...
```

主要接口为 `POST /devices`、`POST /runs`、`POST /runs/{id}/measurements`、`POST /runs/{id}/review` 和 `GET /runs/{id}/summary`。
