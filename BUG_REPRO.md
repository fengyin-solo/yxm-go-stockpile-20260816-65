# Bug 是什么

低库存筛选链路会漏报应该进入预警列表的库存，并且 HTTP 查询参数 `low_stock=true` 没有按低库存模式筛选。

# 如何触发

在当前仓库根目录写入一个覆盖低库存筛选的回归测试：创建一个数量刚好等于 `MinStock` 的商品、一个已经停用但仍有库存且低于 `MinStock` 的商品、一个库存充足的商品，然后分别调用 `InventoryService.ListStockLevels(... LowStock: true)` 和 `/api/v1/stock?low_stock=true`。

# 错误信息

测试会稳定失败，关键错误类似：

```text
service low-stock product ids = [], want [<active-low-product-id> <inactive-low-product-id>]
```
