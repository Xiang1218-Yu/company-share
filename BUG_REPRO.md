# BUG_REPRO

## Bug 是什么

应用装配 HTTP server 时把读超时错误地套用了写超时，配置值没有完整传递。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/server -run '^TestAppPropagatesReadAndWriteTimeouts$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestAppPropagatesReadAndWriteTimeouts (0.13s)
    timeout_config_test.go:22: HTTP 超时未按配置传递: read=11s write=11s
FAIL
FAIL	company-share/internal/server	1.146s
FAIL
```
