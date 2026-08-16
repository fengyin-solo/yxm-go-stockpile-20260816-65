# Bug 是什么

service、store、validator 测试同时失败，涉及空白字符清理、低库存判断和内存仓库对象隔离。

# 如何触发

运行：

```text
go test ./internal/service ./internal/store ./internal/validator
```

# 错误信息

关键失败包括：

```text
Name = "  Main Warehouse  ", want normalized
should have 0 low-stock items, got 1
clone leaked name
trimSpace("  hello  ") = "hello  ", want "hello"
```
