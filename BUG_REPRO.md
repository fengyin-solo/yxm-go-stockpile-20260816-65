# Bug 是什么

商品 SKU 归一、按 SKU 查询、库存出库扣减和仓库读取隔离同时出现回归，导致商品和库存流程的既有测试失败。

# 如何触发

在 bug 环境根目录运行：

```text
go test ./internal/service ./internal/store -count=20
```

# 错误信息

关键失败包括：

```text
SKU = "sku-001", want uppercased
after out: Quantity = 130, want 70
GetBySKU: err=not found
clone leaked name
```
