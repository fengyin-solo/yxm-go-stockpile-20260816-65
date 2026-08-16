# Bug 是什么

认证 token 比较、默认配置回退、日志级别解析和限流边界同时出现回归，导致基础能力相关测试成批失败。

# 如何触发

在记录对应的 bug 环境根目录运行：

```text
go test ./internal/auth ./internal/config ./internal/logger ./internal/middleware -count=20
```

# 错误信息

会稳定出现以下几类失败：

```text
same tokens should match
Addr should not be empty
ParseLevel("INFO") = DEBUG, want INFO
4th request should be rejected
```
