package contract_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	sdk "github.com/CsJsss/cs2-uuyp-sdk/generated/go"
)

func TestWire(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("DeviceId") != "demo" {
			t.Error("missing authentication or device header")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /api/youpin/bff/new/commodity/v1/commodity/list/zeroCDLease":
			if !reflect.DeepEqual(body, map[string]any{"Sessionid": "demo", "pageIndex": 1.0, "pageSize": 20.0, "whetherMerge": 0.0}) {
				t.Errorf("query: %#v", body)
			}
			io.WriteString(w, `{"code":9004001,"data":null}`)
		case "PUT /api/commodity/Commodity/PriceChangeWithLeaseV2":
			var want map[string]any
			json.Unmarshal([]byte(`{"Commoditys":[{"CommodityId":42,"IsCanLease":true,"IsCanSold":false,"LeaseDeposit":"99.00","LeaseMaxDays":7,"LeaseUnitPrice":0.5}],"Sessionid":"demo"}`), &want)
			if !reflect.DeepEqual(body, want) {
				t.Errorf("write: %#v", body)
			}
			io.WriteString(w, `{"Code":0,"Data":{"SuccessCount":0,"FailCount":1,"Commoditys":[{"CommodityId":42,"IsSuccess":0,"Message":null}]}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL: server.URL}}
	cfg.AddDefaultHeader("DeviceId", "demo")
	client := sdk.NewAPIClient(cfg)
	ctx := context.WithValue(context.Background(), sdk.ContextAccessToken, "test")
	query := sdk.NewListingQuery(1, 20)
	query.SetSessionid("demo")
	query.SetWhetherMerge(0)
	page, _, err := client.LeaseAPI.ListZeroCDListings(ctx).ListingQuery(*query).Execute()
	if err != nil || page.Code != 9004001 || page.Data.Get() != nil {
		t.Fatalf("page %v, %v", page, err)
	}
	item := sdk.NewRepriceItem(42, true, false, "99.00", 7, 0.5)
	req := sdk.NewRepriceRequest([]sdk.RepriceItem{*item}, "demo")
	resp, _, err := client.LeaseWriteAPI.ChangeLeasePrice(ctx).RepriceRequest(*req).Execute()
	if err != nil || resp.Code != 0 || resp.Data == nil || resp.Data.GetFailCount() != 1 || len(resp.Data.Commoditys) != 1 || resp.Data.Commoditys[0].GetCommodityId() != 42 || resp.Data.Commoditys[0].GetIsSuccess() != 0 {
		t.Fatalf("receipt %v, %v", resp, err)
	}
}

func TestBusinessResults(t *testing.T) {
	var receipt sdk.PublishLeaseResponse
	if err := json.Unmarshal([]byte(`{"Code":0,"Data":[{"AssetId":42,"Status":0,"Remark":"押金与市场价相差较大"}]}`), &receipt); err != nil || receipt.Code != 0 || len(receipt.Data) != 1 || receipt.Data[0].Status == nil || receipt.Data[0].GetStatus() != 0 || receipt.Data[0].GetRemark() == "" {
		t.Fatalf("publish rejection: %v %v", receipt, err)
	}
	var pre sdk.PrecheckPurchaseMarkupResponse
	if err := json.Unmarshal([]byte(`{"code":30010027,"data":{"rankFirstPrice":"12.00","maxPurchasePrice":"14.00","markUpRatio":"1"}}`), &pre); err != nil || pre.Code != 30010027 || pre.Data == nil || pre.Data.GetRankFirstPrice() != "12.00" {
		t.Fatalf("price confirmation: %v %v", pre, err)
	}
	var init sdk.GetUploadPricingResponse
	if err := json.Unmarshal([]byte(`{"code":0,"timestamp":"123","data":{"zeroCDRentSupportTempateMap":{"demo":true}}}`), &init); err != nil || init.GetTimestamp() != "123" || init.Data == nil || !init.Data.GetZeroCDRentSupportTempateMap()["demo"] {
		t.Fatalf("upload init: %v %v", init, err)
	}
}

func TestLeasedOutStatisticsDataDesc(t *testing.T) {
	const desc = "件数：2｜价值：¥123.45｜总租金：¥1.20/天"
	var resp sdk.ListLeasedOutResponse
	if err := json.Unmarshal([]byte(`{"code":0,"data":{"statisticsDataDesc":"件数：2｜价值：¥123.45｜总租金：¥1.20/天","totalCount":2}}`), &resp); err != nil || resp.Data == nil || !resp.Data.HasStatisticsDataDesc() || resp.Data.GetStatisticsDataDesc() != desc || resp.Data.GetTotalCount() != 2 {
		t.Fatalf("leased out stats: %+v %v", resp.Data, err)
	}
}

func TestListMarketSalesV2UpperCase(t *testing.T) {
	var resp sdk.ListMarketSalesV2Response
	if err := json.Unmarshal([]byte(`{"Code":0,"Msg":"success","Data":{"commodityList":[]}}`), &resp); err != nil || resp.Code != 0 || resp.GetMsg() != "success" || resp.Data == nil {
		t.Fatalf("v2 sales response: %+v, %v", resp, err)
	}
}

func TestInventoryTrend(t *testing.T) {
	op := sdk.OpGetInventoryTrend()
	if op.Write || op.Method != "POST" || op.Path != "/api/youpin/commodity-agg/inventory/trend/data" {
		t.Fatal(op)
	}
	var resp sdk.InventoryTrendResponse
	if err := json.Unmarshal([]byte(`{"code":0,"data":{"lastPageFlag":1,"itemsInfos":[{"commodityName":"A","assetMergeCount":1,"assetBuyPrice":"","marketPrice":"12.5","profitAndLossRange":""}],"profitAndLossRangeTotal":"-1.43"}}`), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data == nil || resp.Data.GetProfitAndLossRangeTotal() != "-1.43" || len(resp.Data.ItemsInfos) != 1 || resp.Data.ItemsInfos[0].GetMarketPrice() != "12.5" {
		t.Fatal(resp)
	}
}

func TestListOrderTodos(t *testing.T) {
	const path = "/api/youpin/bff/trade/todo/v1/orderTodo/list"
	if op := sdk.OpListOrderTodos(); op.Method != "POST" || op.Path != path || op.Write {
		t.Fatalf("unexpected operation %+v", op)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != path {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var query map[string]any
		if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
			t.Error(err)
		}
		page := query["pageIndex"]
		if !reflect.DeepEqual(query, map[string]any{"userId": 42.0, "pageIndex": page, "pageSize": 20.0, "Sessionid": "demo"}) {
			t.Errorf("unexpected query %+v", query)
		}
		w.Header().Set("Content-Type", "application/json")
		switch page {
		case 1.0:
			io.WriteString(w, `{"code":0,"data":[{"orderNo":"90071992547409933","commodityName":"M9","message":"待您发送报价"}]}`)
		case 2.0:
			io.WriteString(w, `{"code":0,"data":[]}`)
		default:
			t.Errorf("unexpected page %v", page)
		}
	}))
	defer server.Close()
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL: server.URL}}
	client := sdk.NewAPIClient(cfg)
	for page := int32(1); page <= 2; page++ {
		q := sdk.NewOrderTodoQuery(42, page, 20, "demo")
		resp, _, err := client.TradeAPI.ListOrderTodos(context.Background()).OrderTodoQuery(*q).Execute()
		if err != nil || resp.Code != 0 || resp.Data == nil || len(resp.Data) != 2-int(page) {
			t.Fatalf("page %d: %+v, %v", page, resp, err)
		}
		if page == 1 {
			item := resp.Data[0]
			if item.GetOrderNo() != "90071992547409933" || item.GetCommodityName() != "M9" || item.GetMessage() != "待您发送报价" {
				t.Fatalf("unexpected todo %+v", item)
			}
		}
	}
}
