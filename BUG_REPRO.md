# BUG_REPRO

## Bug 是什么

看板统计调用的公开计数条件与公开列表的可见性范围不一致。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestDashboardCountsOnlyPublicCommands$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestDashboardCountsOnlyPublicCommands (0.01s)
    dashboard_visibility_test.go:60: 看板公开指令总数错误: 1
FAIL
FAIL	company-share/internal/verification	0.759s
FAIL
```
