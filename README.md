# 耐火试验证据治理服务

本项目为建筑材料耐火试验提供单案件质量治理 HTTP JSON API。系统将试样基线、调湿与校准门禁、受控试验、偏差整改、独立复核和证据封存串成可重放的状态闭环，并使用事件修订、摘要链和规范 JSON 清单检测陈旧写入与证据篡改。

服务仅监听回环地址。默认地址为 `127.0.0.1:19081`，可通过 `-addr` 调整；也可设置 `PORT`，此时绑定 `127.0.0.1:<PORT>`。普通模式的数据默认保存到 `./firetest-data`，可用 `-data-dir` 指定其他目录。

## 构建与运行

```bash
go build ./cmd/firetestd
go run ./cmd/firetestd -addr=127.0.0.1:19081 -data-dir=./firetest-data
```

完整回环自检会使用临时目录启动真实 HTTP 服务，推进包含偏差整改的完整业务流程，校验封存包后自行退出：

```bash
go run ./cmd/firetestd -self-check -addr=127.0.0.1:19081
```

## API 使用约定

写请求必须提供 `X-Request-ID` 和 `X-Expected-Revision`。创建案件时修订为 `0`，后续命令使用上一次响应中的 `revision`。相同 `request_id` 与相同请求体会返回首次保存的响应；相同标识配不同请求体会返回冲突。JSON 解码拒绝未知字段，请求体上限为 1 MiB。

主要路由位于 `/api/v1/cases`：创建案件后依次调用基线冻结、门禁、试验启动与完成、必要的整改及定向复验、独立复核和封存命令。复核退回 `BASELINE` 后可调用 `POST /api/v1/cases/{case_id}/baseline/correct`，提交需变化的基线字段、`correction_reason` 和 `operator_id`；更正完成后仍通过原冻结入口重新进入主流程。

门禁请求可使用 `furnace_calibration` 和 `sensor_calibrations` 登记校准标识、`valid_from`、`valid_until` 和 `evidence_digest`，并以 `planned_test_at` 核验有效期覆盖。传感器类别使用 `furnace_temperature`、`pressure` 和 `specimen_temperature`。定向复验必须通过 `remediation_id` 引用当前有效整改，整改可用 `affected_criteria` 声明影响矩阵。

`GET /api/v1/cases/{case_id}` 查询当前状态和活动试验会话，`GET /api/v1/cases/{case_id}/timeline` 查询包含事件业务数据的审计时间线，`GET /api/v1/cases/{case_id}/review/readiness?reviewer_id=<id>` 只读查询五类证据缺口、人员冲突和建议退回阶段，`GET /api/v1/cases/{case_id}/archive/verify` 重放并验证封存证据。

## 测试

```bash
go test ./...
```

事件数据使用长度前缀记录、记录校验和和逐事件摘要链保存。封存目录为案件专属只读位置；案件进入 `SEALED` 后所有领域写命令都会被拒绝。
