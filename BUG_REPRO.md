# BUG_REPRO

## Bug 是什么

创建指令先写入主体，再分别写标签和占位符；关联写入失败时没有把已写入的主体一并回滚。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestCommandCreateRollsBackWhenRelationshipWriteFails$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestCommandCreateRollsBackWhenRelationshipWriteFails (0.00s)
    command_consistency_test.go:53: 关联写入失败后残留主指令: 1
FAIL
FAIL	company-share/internal/verification	0.628s
FAIL
```
