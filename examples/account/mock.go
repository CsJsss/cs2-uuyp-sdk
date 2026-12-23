package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	api "github.com/CsJsss/cs2-uuyp-sdk/generated/go"
)

func mockServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/common/ClientInfo/AndroidInfo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"Code":0}`)
	})
	mux.HandleFunc("/api/device/app", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"msg":"","data":{"uk":"mock-uk","deviceUk":"mock-device-uk"}}`)
	})
	mux.HandleFunc(api.OpGetUserInfo().Path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"Code":0,"Data":{"UserId":42}}`)
	})
	return httptest.NewServer(mux)
}
