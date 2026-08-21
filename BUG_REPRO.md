# BUG_REPRO

## Bug 是什么

公开查询在仓储层使用了与可见性相反的过滤条件，导致私有指令被当作公开内容返回。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestPublicCommandQueryExcludesPrivateCommands$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestPublicCommandQueryExcludesPrivateCommands (0.00s)
    public_query_test.go:52: 公开查询返回了错误范围: total=1 rows=[{{private 2026-08-21 11:59:31.320521 +0800 +0800 2026-08-21 11:59:31.320577 +0800 +0800 {0001-01-01 00:00:00 +0000 UTC false}} private echo private  cat-1 user-1 0 false {{cat-1 2026-08-21 11:59:31.320236 +0800 +0800 2026-08-21 11:59:31.320236 +0800 +0800 {0001-01-01 00:00:00 +0000 UTC false}} general  0} {{user-1 2026-08-21 11:59:31.320423 +0800 +0800 2026-08-21 11:59:31.320423 +0800 +0800 {0001-01-01 00:00:00 +0000 UTC false}} user@example.com x User  member} [] []}]
FAIL
FAIL	company-share/internal/verification	0.853s
FAIL
```
