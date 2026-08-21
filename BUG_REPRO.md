# BUG_REPRO

## Bug 是什么

标签关联重复后，JOIN 结果被重复计数，Count 与分页查询没有基于同一去重集合。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestTagSearchKeepsCountAndPageConsistent$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestTagSearchKeepsCountAndPageConsistent (0.03s)
    tag_paging_test.go:57: 标签分页统计不一致: total=3 rows=1
FAIL
FAIL	company-share/internal/verification	1.179s
FAIL
```
