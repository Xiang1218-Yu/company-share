# BUG_REPRO

## Bug 是什么

注册流程未在查询、写入和冲突转换前统一规范化邮箱，大小写或空白变体最终泄漏数据库唯一约束错误。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestRegisterNormalizesEmailBeforeConflictCheck$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestRegisterNormalizesEmailBeforeConflictCheck (0.12s)
    email_identity_test.go:53: 重复邮箱没有返回统一冲突错误: UNIQUE constraint failed: users.email
FAIL
FAIL	company-share/internal/verification	0.691s
FAIL
```
