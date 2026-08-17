# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查一个巡护车重复占用的问题，先不要修改代码。

车辆预约的规则是同一辆车同一时段只能给一个巡护组，并发请求按提交时间排序、最早提交的占用，后来的被拒并收到冲突提示和空闲车辆推荐。

现在出现这种情况：V1 上已经有两笔首尾相接、彼此不重叠的占用——A 组 08:00-10:00（07:00 提交）和 B 组 10:00-12:00（09:00 提交）。这时 C 组申请 09:00-11:00，提交时间是 08:00，比 A 晚、比 B 早。按规则 C 应该输给 A 组并拿到冲突提示，但系统把 C 判为占用成功，只把 B 组挤掉了。查 V1 的占用列表，最后同时留着 A 组 08:00-10:00 和 C 组 09:00-11:00 两条记录，时间段是重叠的——两个巡护组被排到同一辆车的同一时间。只有一笔既有占用时一切正常，所以这个问题一直没被发现。

请定位根因：具体是哪个 Go 文件、哪个符号、这个符号的什么错误行为，以及该行为如何一步步导致上面的现象（包括为什么只有一笔既有占用时看起来是对的）。请给出实际代码阅读或定向复现证据。先只提交排查结论，不要改动仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t014-02
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t014-02.git
- parent SHA：3ab1810f1609e579de13d04f9fdf01be44146526

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t014-02.git bug-repro
cd bug-repro
git checkout --detach 3ab1810f1609e579de13d04f9fdf01be44146526
go test ./internal/store -run "^TestReserveVehicleNeverLeavesOverlappingOccupations$|^TestReserveVehicleStraddlingRequestWinsWhenEarliest$|^TestReserveVehicleTieKeepsIncumbent$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/store -run "^TestReserveVehicleNeverLeavesOverlappingOccupations$|^TestReserveVehicleStraddlingRequestWinsWhenEarliest$|^TestReserveVehicleTieKeepsIncumbent$" -count=1 -v
FAIL	github.com/hualong/patrol/internal/store [build failed]
FAIL

```

stderr：

```text
# github.com/hualong/patrol/internal/store [github.com/hualong/patrol/internal/store.test]
internal/store/reservation_multi_overlap_test.go:25:7: undefined: newTestStore
internal/store/reservation_multi_overlap_test.go:31:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:32:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:33:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:37:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:38:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:39:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:53:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:54:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:55:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:55:16: too many errors

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/store -run "^TestReserveVehicleNeverLeavesOverlappingOccupations$|^TestReserveVehicleStraddlingRequestWinsWhenEarliest$|^TestReserveVehicleTieKeepsIncumbent$" -count=1 -v
FAIL	github.com/hualong/patrol/internal/store [build failed]
FAIL

```

stderr：

```text
# github.com/hualong/patrol/internal/store [github.com/hualong/patrol/internal/store.test]
internal/store/reservation_multi_overlap_test.go:25:7: undefined: newTestStore
internal/store/reservation_multi_overlap_test.go:31:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:32:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:33:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:37:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:38:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:39:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:53:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:54:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:55:16: undefined: mustTime
internal/store/reservation_multi_overlap_test.go:55:16: too many errors

```

## 通过条件

准确定位 internal/store/store.go 中 (*Store).ReserveVehicle 里挑选 incumbent（既有占用）的比较逻辑
说明它保留的是最晚提交而不是最早提交的重叠占用，导致请求与错误的对手比较、赢下裁决并只驱逐比自己晚的那一笔
解释为何最终会留下两条时间段重叠的占用，以及为何只有一笔既有占用时（最早=最晚）行为看起来正确
结论附实际代码阅读或定向复现证据；目标仓库保持零改动
