# API 接口目录

接口名对应 [openapi.yaml](../openapi.yaml) 中的 `operationId`。请求参数和响应结构见该文件。

## 账号与账单

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `getUserInfo` | 查询当前会话对应的用户 ID | `GET /api/user/Account/getUserInfo` |
| `getBalance` | 查询可用、冻结、交易专用及求购余额 | `POST /api/youpin/bff/payment/v1/user/account/info` |
| `listBills` | 分页查询资金流水，包括金额、类型、时间和关联订单号 | `POST /api/youpin/bff/payment/v1/user/userAssets/query/page/v2` |
| `getInventoryTrend` | 分页查询账号持仓收益、饰品明细和价格走势 | `POST /api/youpin/commodity-agg/inventory/trend/data` |

### 持仓收益查询

请求示例为 `{"pageIndex":1,"pageSize":50,"queryType":1}`。从第 1 页开始，确认 `code=0` 后读取 `data`。当 `data.lastPageFlag=0` 时递增 `pageIndex`，遇到 `1` 时停止。

首页已包含账号汇总，可与 `data.itemsInfos` 中的饰品明细一起读取。汇总只取一次，跨页仅合并明细。

| 指标 | 饰品明细字段 | 账号汇总字段 |
|---|---|---|
| 购入价（元） | `assetBuyPrice` | `buyPriceTotal` |
| 市场价（元） | `marketPrice` | `marketPriceTotal` |
| 涨跌（元） | `profitAndLossPrice` | `profitAndLossTotal` |
| 涨跌幅（%） | `profitAndLossRange` | `profitAndLossRangeTotal` |

金额和涨跌幅均为字符串，`"-1.43"` 表示跌幅 1.43%。缺少购入价时，购入价和涨跌相关字段可能为空字符串，应保留为未知值。平台分别用 `ownNoneBuyPriceCount` 和 `rentedNoneBuyPriceCount` 统计缺少购入价的自有库存和出租中饰品数量。账号盈亏以平台汇总字段为准。

## 买卖订单

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `listBuyOrders` | 查询买入订单及所购饰品 | `POST /api/youpin/bff/trade/sale/v1/buy/list` |
| `listSellOrders` | 查询卖出订单、收款金额和手续费 | `POST /api/youpin/bff/trade/sale/v1/sell/list` |
| `listOrderTodos` | 分页查询本人订单待办 | `POST /api/youpin/bff/trade/todo/v1/orderTodo/list` |
| `getOrderDetail` | 查询指定订单的商品明细，支持批量成交订单 | `POST /api/youpin/bff/trade/v1/order/query/detail` |

### 订单待办

使用 `getUserInfo` 返回的 `Data.UserId` 和当前客户端的设备 ID 构造请求。每次调用查询一页。

```go
query := sdk.NewOrderTodoQuery(userID, 1, 20, client.DeviceID())
page, _, err := client.TradeAPI.ListOrderTodos(ctx).OrderTodoQuery(*query).Execute()
```

这里的 `sdk` 指向 `github.com/CsJsss/cs2-uuyp-sdk/generated/go`。确认请求成功且 `code=0` 后读取 `data` 数组。每项包含订单号 `orderNo`、饰品名 `commodityName` 和待办消息 `message`。按订单号去重，满 20 条时继续请求下一页，若整页没有新增订单则停止并检查分页。空数组表示无待办，缺失数据时应核对响应。

接口依据 SteamAuto 的 `get_wait_deliver_list` 整理，尚未通过真实非空响应验证。该列表可能包含非租赁订单。查询不会发送或接受报价。

## 市场行情

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `getTemplateInfo` | 查询饰品模板详情及行情筛选、排序选项 | `POST /api/homepage/v2/detail/template/info` |
| `listMarketSales` | 查询指定模板下的在售报价（V3） | `POST /api/homepage/v3/detail/commodity/list/sell` |
| `listMarketSalesV2` | 查询指定模板下的在售报价（V2） | `POST /api/homepage/v2/detail/commodity/list/sell` |
| `listLeaseQuotes` | 查询同款饰品的短租价、长租价和押金 | `POST /api/homepage/v3/detail/commodity/list/lease` |

## 库存与出租上架

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `listInventory` | 查询库存饰品、交易冷却和可出租状态 | `POST /api/commodity/Inventory/GetUserInventoryDataListV3` |
| `getInventoryExtendInfo` | 按库存资产查询赔付和 0CD 默认配置 | `POST /api/youpin/bff/new/commodity/v3/inv/upload/getInventoryExtendInfo` |
| `getUploadPricing` | 查询租金、押金、租期范围及一键定价系数 | `POST /api/youpin/commodity/inventory/v1/upload/init` |
| `publishLease` | 将库存饰品上架出租 | `POST /api/commodity/Inventory/SellInventoryWithLeaseV2` |

## 出租挂单与租金修改

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `listListings` | 查询普通出租挂单 | `POST /api/youpin/bff/new/commodity/v1/commodity/list/lease` |
| `listZeroCDListings` | 查询 0CD 出租挂单 | `POST /api/youpin/bff/new/commodity/v1/commodity/list/zeroCDLease` |
| `getUserListings` | 按商品 ID 批量查询挂单的租金、押金和租期 | `POST /api/youpin/bff/new/commodity/v1/commodity/batch/user/list` |
| `getRepriceInfo` | 查询指定挂单的改价配置及 0CD 定价方式 | `POST /api/youpin/bff/new/commodity/commodity/change/price/v3/init/info` |
| `changeLeasePrice` | 修改出租挂单的短租价、长租价及 0CD 定价配置 | `PUT /api/commodity/Commodity/PriceChangeWithLeaseV2` |
| `getZeroCDDueCount` | 查询 0CD 即将到期的数量提示和详情链接 | `POST /api/youpin/bff/new/commodity/v1/commodity/zero/cd/soon/due/count` |
| `listZeroCDSoonDue` | 查询即将到期的 0CD 商品明细 | `POST /api/youpin/bff/new/commodity/v1/commodity/zero/cd/soon/due/list` |

## 出租订单与转租

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `listLeasedOut` | 查询出租订单、订单状态、到期时间和全量汇总文案（`statisticsDataDesc`：件数、价值、总租金/天，不随分页变化） | `POST /api/youpin/bff/trade/v1/order/lease/out/list` |
| `getDeliveryType` | 查询出租订单的交付方式 | `GET /api/youpin/bff/order/delivery/type` |
| `checkLeaseButton` | 检查指定订单的操作按钮是否可用 | `GET /api/youpin/bff/order/lease/button/check` |
| `urgeLeaseReturn` | 向承租方发送归还提醒 | `POST /api/youpin/bff/order/lease/urge/return` |
| `checkSubletEquity` | 查询账号的转租权益 | `GET /api/youpin/bff/order/sublet/check/equity` |
| `listSubletCandidates` | 查询可开启转租的订单 | `POST /api/youpin/bff/trade/v1/order/lease/sublet/canEnable/list` |
| `enableSublet` | 为指定订单开启转租并设置定价下限 | `POST /api/youpin/bff/order/sublet/open` |

## 出售与改价

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `getSaleRepriceInfo` | 查询在售商品的当前售价、最低售价和资产信息 | `POST /api/youpin/commodity/commodity/h5/commodity/change/price/init/info` |
| `getUploadPriceLimits` | 按资产查询最高求购价限制及检查开关 | `POST /api/youpin/commodity/inventory/v1/upload/init/query` |
| `checkSaleStore` | 查询店铺的上架状态及离线提示 | `POST /api/youpin/commodity-agg/commodity/h5/sale/onshelf/check/user/store` |
| `checkItemValuation` | 检查商品的拟售价格 | `POST /api/youpin/commodity/item/check/valuation` |
| `changeSalePrice` | 修改在售商品的售价 | `POST /api/youpin/commodity-agg/commodity/h5/sell/change/price` |

## 求购与供货

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `checkPurchaseSession` | 检查求购会话状态 | `POST /api/youpin/bff/trade/purchase/order/checkUserCookie` |
| `getTemplateFilterConfig` | 查询求购模板的筛选条件 | `POST /api/youpin/bff/trade/purchase/order/getTemplateFilterConfig` |
| `getPurchaseOrderDetail` | 查询求购单状态、单价、数量和总价 | `POST /api/youpin/bff/trade/purchase/order/getPurchaseOrderDetail` |
| `listPurchaseSupplyOrders` | 查询求购单关联的供货记录 | `POST /api/youpin/bff/trade/purchase/order/getPurchaseSupplyOrderList` |
| `getPurchaseOrderInfo` | 查询求购单可修改的价格和数量范围 | `POST /api/youpin/bff/trade/purchase/order/getPurchaseOrderInfo` |
| `precheckPurchaseUpdate` | 试算修改求购单后的总额、差价和应付金额 | `POST /api/youpin/bff/trade/purchase/order/preUpdatePurchaseOrderCheck` |
| `updatePurchaseOrder` | 修改求购单价或数量 | `POST /api/youpin/bff/trade/purchase/order/updatePurchaseOrder` |
| `precheckPurchaseMarkup` | 查询一键加价的价格提示和加价比例 | `POST /api/youpin/bff/trade/purchase/order/markUpPreCheck` |
| `markUpPurchase` | 按确认的价格提高求购单价 | `POST /api/youpin/bff/trade/purchase/order/markUp` |

## 功能配置与协议

| 接口名 | 用途 | HTTP 方法与路径 |
|---|---|---|
| `checkCommodityGray` | 查询指定商品功能是否开放 | `GET /api/youpin/commodity-agg/commodity/check/abGray` |
| `getCommodityPageConfig` | 查询商品页面的自定义配置 | `POST /api/youpin/commodity/user/page/config/customize/query` |
| `getAgreementScene` | 按业务场景查询协议配置 | `POST /api/youpin/sysconfig/agreement/scene/get` |
| `getAgreement102` | 查询应用端协议 102 的标题和链接 | `GET /api/youpin/sysconfig/agreement/102/2/app` |
