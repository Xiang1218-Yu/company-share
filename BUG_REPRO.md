# BUG_REPRO

## Bug 是什么

JWT 解析只检查了 HMAC 大类，未限制为系统配置的具体签名算法。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -run '^TestJWTRejectsUnexpectedHMACVariant$' -count=1
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestJWTRejectsUnexpectedHMACVariant (0.00s)
    jwt_algorithm_test.go:47: 非预期 HMAC 算法的令牌不应通过认证
FAIL
FAIL	company-share/internal/verification	0.734s
FAIL
```
