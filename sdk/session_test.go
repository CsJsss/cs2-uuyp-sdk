package uuyp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/CsJsss/cs2-uuyp-sdk/generated/go"
)

func TestAccountSession(t *testing.T) {
	var registrations, refreshes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("App-Version"); got == "" || got != AppVersion {
			t.Errorf("%s: App-Version = %q, want %q", r.URL.Path, got, AppVersion)
		}
		if r.Header.Get("Authorization") != "Bearer demo" || r.Header.Get("DeviceId") != "test-device" || r.Header.Get("DeviceToken") != "test-device" || !json.Valid([]byte(r.Header.Get("Device-Info"))) {
			t.Error("invalid session headers")
		}
		if r.Header.Get("deviceChannel") != "official" || r.Header.Get("App-Source") != "h5" || len(r.Header.Get("requestTag")) != 32 || !strings.HasPrefix(r.Header.Get("User-Agent"), "Android/15 official com.uu898.uuhavequality/") {
			t.Error("missing mobile client headers")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case registerPath:
			registrations.Add(1)
			if r.Method != "GET" || r.URL.Query().Get("DeviceToken") != "test-device" || r.URL.Query().Get("Sessionid") != "test-device" {
				t.Error("bad registration")
			}
			fmt.Fprint(w, `{"Code":0}`)
		case "/api/device/app":
			refreshes.Add(1)
			var payload struct {
				AppVersion string         `json:"appVersion"`
				Data       map[string]any `json:"data"`
				Src        string         `json:"src"`
				Time       int64          `json:"time"`
				UID        string         `json:"uid"`
				Version    string         `json:"version"`
				Sessionid  string         `json:"Sessionid"`
			}
			if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&payload) != nil || payload.AppVersion != AppVersion || payload.Data == nil || payload.Src != "android" || payload.Time == 0 || len(payload.UID) != 36 || payload.Version == "" || payload.Sessionid != "test-device" {
				t.Error("bad device app payload")
			}
			if r.Header.Get("uk") != "" || r.Header.Get("deviceUk") != "" {
				t.Error("credential sent while refreshing")
			}
			fmt.Fprint(w, `{"code":0,"msg":"","data":{"uk":"device-credential","deviceUk":"device-device-uk"}}`)
		case api.OpGetBalance().Path:
			if r.Header.Get("uk") != "device-credential" || r.Header.Get("deviceUk") != "device-device-uk" || r.Header.Get("deviceChannel") != "official" {
				t.Error("missing device credential")
			}
			fmt.Fprint(w, `{"code":0,"data":"{\"availableTotalAmount\":\"4.50\"}"}`)
		case api.OpGetUserInfo().Path:
			if r.Header.Get("uk") != "device-credential" || r.Header.Get("deviceUk") != "device-device-uk" {
				t.Error("missing device credential on read request")
			}
			fmt.Fprint(w, `{"Code":0,"Data":{"UserId":42}}`)
		default:
			t.Error("unexpected path")
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c, err := New(WithToken("demo"), WithDeviceID("test-device"), WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	user, _, err := c.AccountAPI.GetUserInfo(ctx).Execute()
	if err != nil || user.Data.GetUserId() != 42 || registrations.Load() != 1 || refreshes.Load() != 1 {
		t.Fatalf("user lookup failed: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, _, err := c.AccountAPI.GetBalance(ctx).Execute()
			if err != nil || resp == nil || resp.Data.GetAvailableTotalAmount() != "4.50" {
				t.Errorf("balance: %v", err)
			}
		}()
	}
	wg.Wait()
	if registrations.Load() != 1 || refreshes.Load() != 1 {
		t.Fatal("registration or device refresh was duplicated")
	}
	c.session.expires = time.Now().Add(-time.Second)
	if c.session.Headers().Get("uk") != "" || c.session.Headers().Get("deviceUk") != "" {
		t.Fatal("stale credential sent")
	}
	if _, _, err := c.AccountAPI.GetBalance(ctx).Execute(); err != nil || refreshes.Load() != 2 {
		t.Fatalf("refresh failed: %v", err)
	}
}

func TestRegistrationFailureAndRedirect(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case registerPath:
			if count.Add(1) == 1 {
				fmt.Fprint(w, `{"Code":84101}`)
				return
			}
			fmt.Fprint(w, `{"Code":0}`)
		case "/api/device/app":
			fmt.Fprint(w, `{"code":0,"data":{"uk":"device-credential","deviceUk":"device-device-uk"}}`)
		case api.OpGetUserInfo().Path:
			http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
		default:
			t.Error("redirect followed")
		}
	}))
	defer srv.Close()
	c, err := New(WithToken("demo"), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, _, err := c.AccountAPI.GetUserInfo(ctx).Execute(); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, resp, err := c.AccountAPI.GetUserInfo(ctx).Execute(); err == nil || resp == nil || resp.StatusCode != 307 {
		t.Fatal("redirect was not rejected")
	}
	if _, err := New(WithToken("demo"), WithBaseURL("http://example.invalid")); err == nil {
		t.Fatal("accepted insecure origin")
	}
}

func TestMalformedDeviceResponse(t *testing.T) {
	for _, reply := range []string{
		"",
		"bad response",
		`{"code":0}`,
		`{"code":0,"data":{"uk":"","deviceUk":"device-uk"}}`,
		`{"code":0,"data":{"uk":"device-credential","deviceUk":""}}`,
		`{"code":0,"data":{"uk":"bad\r\nuk","deviceUk":"device-uk"}}`,
		`{"code":84104,"data":{"uk":"device-credential","deviceUk":"device-uk"}}`,
	} {
		s := NewSession("demo", "test-device", func(context.Context, string, string, map[string]string, []byte, http.Header) (int, []byte, error) {
			return 200, []byte(reply), nil
		})
		if err := s.EnsureUK(context.Background()); err == nil || s.Headers().Get("uk") != "" || s.Headers().Get("deviceUk") != "" {
			t.Fatalf("invalid UK cached for %q", reply)
		}
	}
	if code, ok := ResponseCode([]byte(`{"Code":0,"code":84104}`)); !ok || !errors.Is(CheckCode(code), ErrRateLimited) {
		t.Fatal("rate limit not recognized")
	}
}
