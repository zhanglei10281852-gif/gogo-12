# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA，再应用仓库内的可信测试补丁；不要在当前修复结果源码上期待重新出现修复前失败。

## 问题现象

惊群报告会把同一批启动重复报成两个尖峰，请先调查，暂时不要修改代码。

同一主机上四个任务在 00:04、00:05、00:06、00:07 启动，5 分钟窗口和阈值 3 下，报告同时出现 00:04 的 Count=4 和 00:05 的 Count=3；它们明显共享后三次执行，应属于同一连续尖峰。相隔十分钟的两批启动又应保持两个事件，host 与 resource 也要独立统计。

请指出具体 Go 文件和符号、错误的去重机制及完整因果链，给出实际证据。先不要改仓库代码。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-12
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-12.git
- parent SHA：6db1d644e9d11fb81b3216ba9bb964fdfef56a63

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-12.git bug-repro
cd bug-repro
git checkout --detach 6db1d644e9d11fb81b3216ba9bb964fdfef56a63
git apply ../BENZHI_VALIDATION/trusted-test.patch
go test ./pkg/timeline -run "^TestDetectSpikes_" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./pkg/timeline -run "^TestDetectSpikes_" -count=1 -v
=== RUN   TestDetectSpikes_CrossingWindowBoundaryIsOneEvent
    spike_behavior_test.go:22: want one four-execution spike, got []timeline.SpikeEvent{timeline.SpikeEvent{Time:time.Date(2024, time.June, 15, 0, 4, 0, 0, time.UTC), Window:300000000000, Count:4, TaskNames:[]string{"a", "b", "c", "d"}, HostOrResource:"host:worker"}, timeline.SpikeEvent{Time:time.Date(2024, time.June, 15, 0, 5, 0, 0, time.UTC), Window:300000000000, Count:3, TaskNames:[]string{"b", "c", "d"}, HostOrResource:"host:worker"}}
--- FAIL: TestDetectSpikes_CrossingWindowBoundaryIsOneEvent (0.00s)
=== RUN   TestDetectSpikes_SeparatedBurstsRemainSeparate
--- PASS: TestDetectSpikes_SeparatedBurstsRemainSeparate (0.00s)
=== RUN   TestDetectSpikes_GroupsByHostAndResource
--- PASS: TestDetectSpikes_GroupsByHostAndResource (0.00s)
=== RUN   TestDetectSpikes_ThunderingHerd
--- PASS: TestDetectSpikes_ThunderingHerd (0.00s)
=== RUN   TestDetectSpikes_NoSpike
--- PASS: TestDetectSpikes_NoSpike (0.00s)
FAIL
FAIL	github.com/ops/cronchecker/pkg/timeline	0.004s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./pkg/timeline -run "^TestDetectSpikes_" -count=1 -v
=== RUN   TestDetectSpikes_CrossingWindowBoundaryIsOneEvent
    spike_behavior_test.go:22: want one four-execution spike, got []timeline.SpikeEvent{timeline.SpikeEvent{Time:time.Date(2024, time.June, 15, 0, 4, 0, 0, time.UTC), Window:300000000000, Count:4, TaskNames:[]string{"a", "b", "c", "d"}, HostOrResource:"host:worker"}, timeline.SpikeEvent{Time:time.Date(2024, time.June, 15, 0, 5, 0, 0, time.UTC), Window:300000000000, Count:3, TaskNames:[]string{"b", "c", "d"}, HostOrResource:"host:worker"}}
--- FAIL: TestDetectSpikes_CrossingWindowBoundaryIsOneEvent (0.02s)
=== RUN   TestDetectSpikes_SeparatedBurstsRemainSeparate
--- PASS: TestDetectSpikes_SeparatedBurstsRemainSeparate (0.00s)
=== RUN   TestDetectSpikes_GroupsByHostAndResource
--- PASS: TestDetectSpikes_GroupsByHostAndResource (0.00s)
=== RUN   TestDetectSpikes_ThunderingHerd
--- PASS: TestDetectSpikes_ThunderingHerd (0.01s)
=== RUN   TestDetectSpikes_NoSpike
--- PASS: TestDetectSpikes_NoSpike (0.00s)
FAIL
FAIL	github.com/ops/cronchecker/pkg/timeline	0.233s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定位 pkg/timeline/spike.go 的 DetectSpikes；解释滚动候选和固定 Unix bucket 去重模型不一致；说明共享执行为何跨 bucket 重复、分离事件为何不应合并；有代码或复现证据且仓库零改动。
