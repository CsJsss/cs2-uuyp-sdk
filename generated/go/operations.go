// Code generated from openapi.yaml by scripts/go_operations.py. DO NOT EDIT.
package uuyp

// Operation describes a route for callers using their own HTTP transport.
type Operation struct {
	Method, Path string
	Write        bool
}

func OpGetUserInfo() Operation {
	return Operation{Method: "GET", Path: "/api/user/Account/getUserInfo", Write: false}
}

func OpGetBalance() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/payment/v1/user/account/info", Write: false}
}

func OpListBills() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/payment/v1/user/userAssets/query/page/v2", Write: false}
}

func OpListBuyOrders() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/sale/v1/buy/list", Write: false}
}

func OpListSellOrders() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/sale/v1/sell/list", Write: false}
}

func OpListOrderTodos() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/todo/v1/orderTodo/list", Write: false}
}

func OpGetOrderDetail() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/v1/order/query/detail", Write: false}
}

func OpGetTemplateInfo() Operation {
	return Operation{Method: "POST", Path: "/api/homepage/v2/detail/template/info", Write: false}
}

func OpListMarketSales() Operation {
	return Operation{Method: "POST", Path: "/api/homepage/v3/detail/commodity/list/sell", Write: false}
}

func OpListMarketSalesV2() Operation {
	return Operation{Method: "POST", Path: "/api/homepage/v2/detail/commodity/list/sell", Write: false}
}

func OpGetInventoryTrend() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity-agg/inventory/trend/data", Write: false}
}

func OpListInventory() Operation {
	return Operation{Method: "POST", Path: "/api/commodity/Inventory/GetUserInventoryDataListV3", Write: false}
}

func OpGetInventoryExtendInfo() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v3/inv/upload/getInventoryExtendInfo", Write: false}
}

func OpGetUploadPricing() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity/inventory/v1/upload/init", Write: false}
}

func OpListLeaseQuotes() Operation {
	return Operation{Method: "POST", Path: "/api/homepage/v3/detail/commodity/list/lease", Write: false}
}

func OpListListings() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v1/commodity/list/lease", Write: false}
}

func OpListZeroCDListings() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v1/commodity/list/zeroCDLease", Write: false}
}

func OpGetUserListings() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v1/commodity/batch/user/list", Write: false}
}

func OpGetRepriceInfo() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/commodity/change/price/v3/init/info", Write: false}
}

func OpGetZeroCDDueCount() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v1/commodity/zero/cd/soon/due/count", Write: false}
}

func OpListZeroCDSoonDue() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/new/commodity/v1/commodity/zero/cd/soon/due/list", Write: false}
}

func OpListLeasedOut() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/v1/order/lease/out/list", Write: false}
}

func OpGetDeliveryType() Operation {
	return Operation{Method: "GET", Path: "/api/youpin/bff/order/delivery/type", Write: false}
}

func OpCheckLeaseButton() Operation {
	return Operation{Method: "GET", Path: "/api/youpin/bff/order/lease/button/check", Write: false}
}

func OpCheckSubletEquity() Operation {
	return Operation{Method: "GET", Path: "/api/youpin/bff/order/sublet/check/equity", Write: false}
}

func OpListSubletCandidates() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/v1/order/lease/sublet/canEnable/list", Write: false}
}

func OpPublishLease() Operation {
	return Operation{Method: "POST", Path: "/api/commodity/Inventory/SellInventoryWithLeaseV2", Write: true}
}

func OpChangeLeasePrice() Operation {
	return Operation{Method: "PUT", Path: "/api/commodity/Commodity/PriceChangeWithLeaseV2", Write: true}
}

func OpUrgeLeaseReturn() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/order/lease/urge/return", Write: true}
}

func OpEnableSublet() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/order/sublet/open", Write: true}
}

func OpGetSaleRepriceInfo() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity/commodity/h5/commodity/change/price/init/info", Write: false}
}

func OpGetUploadPriceLimits() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity/inventory/v1/upload/init/query", Write: false}
}

func OpCheckSaleStore() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity-agg/commodity/h5/sale/onshelf/check/user/store", Write: false}
}

func OpCheckItemValuation() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity/item/check/valuation", Write: false}
}

func OpChangeSalePrice() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity-agg/commodity/h5/sell/change/price", Write: true}
}

func OpCheckPurchaseSession() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/checkUserCookie", Write: false}
}

func OpGetTemplateFilterConfig() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/getTemplateFilterConfig", Write: false}
}

func OpGetPurchaseOrderDetail() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/getPurchaseOrderDetail", Write: false}
}

func OpListPurchaseSupplyOrders() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/getPurchaseSupplyOrderList", Write: false}
}

func OpGetPurchaseOrderInfo() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/getPurchaseOrderInfo", Write: false}
}

func OpPrecheckPurchaseUpdate() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/preUpdatePurchaseOrderCheck", Write: false}
}

func OpPrecheckPurchaseMarkup() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/markUpPreCheck", Write: false}
}

func OpUpdatePurchaseOrder() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/updatePurchaseOrder", Write: true}
}

func OpMarkUpPurchase() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/bff/trade/purchase/order/markUp", Write: true}
}

func OpCheckCommodityGray() Operation {
	return Operation{Method: "GET", Path: "/api/youpin/commodity-agg/commodity/check/abGray", Write: false}
}

func OpGetCommodityPageConfig() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/commodity/user/page/config/customize/query", Write: false}
}

func OpGetAgreementScene() Operation {
	return Operation{Method: "POST", Path: "/api/youpin/sysconfig/agreement/scene/get", Write: false}
}

func OpGetAgreement102() Operation {
	return Operation{Method: "GET", Path: "/api/youpin/sysconfig/agreement/102/2/app", Write: false}
}
