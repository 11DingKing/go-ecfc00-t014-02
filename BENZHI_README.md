# BENZHI_README

## 项目说明

- 项目：11DingKing/go-ecfc00-t014-02
- 项目用途：A self-contained Go backend for the 祁连山华隆保护站 (Qilian Hualong Protection Station) that lets station dispatchers coordinate patrol groups, patrol vehicles, fire-watchtower lookouts and patrol terminals. It implements four workflows with the station's business rules, a timestamp-sorted vehicle-occupancy concurrency boundary, 30-minute reporting SLA, 50m off-route 漏巡 detection, shift-handover accountability, and offline-terminal caching with timestamp-ordered backfill and event-ID dedup.
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-57-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-57-arm64 linux/arm64
docker run -it benzhi-task-57-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-57-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/store -run "^TestReserveVehicleNeverLeavesOverlappingOccupations$|^TestReserveVehicleStraddlingRequestWinsWhenEarliest$|^TestReserveVehicleTieKeepsIncumbent$" -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
