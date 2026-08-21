# BUG_REPRO

## Bug 是什么

删除流程只删除主体记录，关联的占位符等依赖数据没有在同一清理链路中处理。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestDeleteRemovesCommandPlaceholdersByCommandID$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestDeleteRemovesCommandPlaceholdersByCommandID (0.00s)
    delete_lifecycle_test.go:50: 删除指令后占位符仍残留: 1
FAIL
FAIL	company-share/internal/verification	0.700s
FAIL
```
