# BUG_REPRO

## Bug 是什么

使用记录流程只在参数非空时渲染模板，缺失参数时仍会继续写入成功使用记录。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestUseWithMissingPlaceholderReturnsErrorWithoutUsage$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestUseWithMissingPlaceholderReturnsErrorWithoutUsage (0.01s)
    use_error_test.go:50: 缺少占位符参数时应返回渲染错误
FAIL
FAIL	company-share/internal/verification	0.845s
FAIL
```
