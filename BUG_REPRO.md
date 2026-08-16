# Bug 是什么

认证、配置、日志和限流基础包同时出现行为回归。

# 如何触发

运行：

```text
go test ./internal/auth ./internal/config ./internal/logger ./internal/middleware
```

# 错误信息

关键失败包括：

```text
user = "ALICE", want alice
intEnv = 0, want 42
debug/info should be filtered
ip-b should have its own quota
```
