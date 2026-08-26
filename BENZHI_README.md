# BENZHI_README

## 项目说明
- 项目：benzhi-project-8819217d-caef-442d-8f1e-e3d69ba04448
- 项目用途：面向建筑材料耐火试验见证人员的质量治理 HTTP 服务，完整实现试样基线、调湿与校准门禁、受控试验、偏差整改、独立复核、确定性证据封存及重放验证闭环。
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 项目描述
- 项目名称：firetest-evidence-governance
- 项目介绍：面向建筑材料耐火试验见证人员的质量治理服务，以单个试验案件为聚合根，将试样基线、调湿与设备校准、受控试验、异常整改、独立复核和证据封存串成可验证的状态闭环。
- 项目概述：面向建筑材料耐火试验见证人员的质量治理服务，以单个试验案件为聚合根，将试样基线、调湿与设备校准、受控试验、异常整改、独立复核和证据封存串成可验证的状态闭环。
- 核心工作流：执行人员创建耐火试验案件并冻结试样基线，完成调湿记录和设备校准门禁后启动试验；若出现偏差则暂停、提交整改并复验，满足判定条件后由未参与执行的复核人员批准，最后生成确定性证据包并将案件封存为只读状态。
- 对外接口：仅提供版本化 HTTP JSON API，覆盖案件命令、状态查询、审计时间线和封存包校验；服务支持 -addr=127.0.0.1:<port>，默认监听 127.0.0.1:19081，也可读取 PORT 并绑定 127.0.0.1:<PORT>，不得默认绑定 0.0.0.0 或常见低位端口。

## 标准构建、运行和测试命令
进入容器后执行：
cd '/app' && GOTOOLCHAIN=local go build ./...

cd /app && GOTOOLCHAIN=local go run ./cmd/firetestd -self-check -addr=127.0.0.1:19081

cd '/app' && GOTOOLCHAIN=local go test ./...

## Docker 构建和进入容器
chmod +x build_benzhi_docker.sh

./build_benzhi_docker.sh benzhi-project-8819217d-caef-442d-8f1e-e3d69ba04448-amd64 linux/amd64

./build_benzhi_docker.sh benzhi-project-8819217d-caef-442d-8f1e-e3d69ba04448-arm64 linux/arm64

docker run -it benzhi-project-8819217d-caef-442d-8f1e-e3d69ba04448-amd64:latest

## 题目验证命令
1. 预期退出码 0：`go test ./...`
2. 预期退出码 0：`go run ./cmd/firetestd -self-check -addr=127.0.0.1:19081`
