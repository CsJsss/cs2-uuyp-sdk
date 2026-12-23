package uuyp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// AppVersion is the Android client version shared by all session requests.
	AppVersion = "5.52.3"

	registerPath  = "/api/common/ClientInfo/AndroidInfo"
	deviceAppPath = "/api/device/app"
	ukLifetime    = 30 * time.Second
)

// DeviceRequest lets an application use its own transport for device requests.
type DeviceRequest func(ctx context.Context, method, path string, query map[string]string, body []byte, headers http.Header) (int, []byte, error)

// Session belongs to one account and device. Do not copy a Session.
type Session struct {
	token, deviceID string
	send            DeviceRequest
	registerMu      sync.Mutex
	registered      bool
	refreshMu       sync.Mutex
	mu              sync.RWMutex
	uk, deviceUk    string
	expires         time.Time
}

// NewSession is for applications that already have an HTTP transport.
// Pass an empty deviceID to generate a new ID for this session.
func NewSession(token, deviceID string, send DeviceRequest) *Session {
	if deviceID == "" {
		deviceID = randomHex(12)
	}
	return &Session{token: strings.TrimSpace(token), deviceID: deviceID, send: send}
}

func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		panic("uuyp: system randomness unavailable")
	}
	return hex.EncodeToString(buf)
}

func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (s *Session) DeviceID() string { return s.deviceID }

// Headers returns a fresh set of device headers. Do not log them.
func (s *Session) Headers() http.Header {
	h := http.Header{}
	tag := strings.ToUpper(randomHex(16))
	h.Set("Authorization", "Bearer "+s.token)
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("User-Agent", "Android/15 official com.uu898.uuhavequality/"+AppVersion+" okhttp/4.9.3")
	h.Set("App-Version", AppVersion)
	h.Set("AppType", "4")
	h.Set("deviceType", "1")
	h.Set("deviceChannel", "official")
	h.Set("deviceBrand", "xiaomi")
	h.Set("systemVersion", "15")
	h.Set("currentTheme", "Light")
	h.Set("package-type", "uuyp")
	h.Set("App-Source", "h5")
	h.Set("Accept-Language", "zh-CN,zh;q=0.8")
	h.Set("requestTag", tag)
	h.Set("traceId", randomHex(16))
	h.Set("DeviceToken", s.deviceID)
	h.Set("DeviceId", s.deviceID)
	h.Set("Gameid", "730")
	h.Set("platform", "android")
	if uk, deviceUk := s.cachedUK(); uk != "" {
		h.Set("uk", uk)
		if deviceUk != "" {
			h.Set("deviceUk", deviceUk)
		}
	}
	info, _ := json.Marshal(map[string]any{
		"deviceId": s.deviceID, "deviceType": s.deviceID, "hasSteamApp": 1,
		"requestTag": tag, "systemName": "Android", "systemVersion": "15",
	})
	h.Set("Device-Info", string(info))
	return h
}

// Register registers once per session. A failed registration is not cached.
func (s *Session) Register(ctx context.Context) error {
	s.registerMu.Lock()
	defer s.registerMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.registered {
		return nil
	}
	if s.send == nil {
		return errors.New("uuyp: missing device transport")
	}
	query := map[string]string{"DeviceToken": s.deviceID, "Sessionid": s.deviceID}
	status, body, err := s.send(ctx, http.MethodGet, registerPath, query, nil, s.Headers())
	if err != nil {
		return fmt.Errorf("uuyp register: %w", err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("uuyp register: HTTP %d", status)
	}
	var result struct {
		Code *int `json:"Code"`
	}
	if json.Unmarshal(body, &result) != nil || result.Code == nil {
		return errors.New("uuyp: invalid registration response")
	}
	if err := CheckCode(*result.Code); err != nil {
		return err
	}
	s.registered = true
	return nil
}

func (s *Session) cachedUK() (string, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if time.Now().Before(s.expires) {
		return s.uk, s.deviceUk
	}
	return "", ""
}

// EnsureUK refreshes the short-lived device credential used by business requests.
func (s *Session) EnsureUK(ctx context.Context) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if uk, _ := s.cachedUK(); uk != "" {
		return nil
	}
	if s.send == nil {
		return errors.New("uuyp: missing device transport")
	}
	uk, deviceUk, err := s.fetchUK(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.uk, s.deviceUk, s.expires = uk, deviceUk, time.Now().Add(ukLifetime)
	s.mu.Unlock()
	return nil
}

func (s *Session) fetchUK(ctx context.Context) (string, string, error) {
	payload, err := json.Marshal(struct {
		AppVersion string         `json:"appVersion"`
		Data       map[string]any `json:"data"`
		Src        string         `json:"src"`
		Time       int64          `json:"time"`
		UID        string         `json:"uid"`
		Version    string         `json:"version"`
		Sessionid  string         `json:"Sessionid"`
	}{
		AppVersion: AppVersion,
		Data: map[string]any{
			"manu": "xiaomi", "brand": "xiaomi", "model": "2211133C",
			"os": "Android", "osvn": "15",
			"fp":  "xiaomi/2211133C/xiaomi:15/UKQ1.231003.002/15:user/release-keys",
			"pkg": "com.uu898.uuhavequality", "vn": AppVersion,
		},
		Src:       "android",
		Time:      time.Now().UnixMilli(),
		UID:       randomUUID(),
		Version:   "v1.0.0",
		Sessionid: s.deviceID,
	})
	if err != nil {
		return "", "", err
	}
	status, resp, err := s.send(ctx, http.MethodPost, deviceAppPath, nil, payload, s.Headers())
	if err != nil {
		return "", "", fmt.Errorf("uuyp device: %w", err)
	}
	if status != http.StatusOK {
		return "", "", fmt.Errorf("uuyp device: HTTP %d", status)
	}
	var result struct {
		Code *int `json:"code"`
		Data *struct {
			UK       string `json:"uk"`
			DeviceUk string `json:"deviceUk"`
		} `json:"data"`
	}
	if json.Unmarshal(resp, &result) != nil || result.Code == nil {
		return "", "", errors.New("uuyp: invalid device response")
	}
	if err := CheckCode(*result.Code); err != nil {
		return "", "", err
	}
	valid := func(v string) bool { return strings.TrimSpace(v) != "" && !strings.ContainsAny(v, "\r\n") }
	if result.Data == nil || !valid(result.Data.UK) || !valid(result.Data.DeviceUk) {
		return "", "", errors.New("uuyp: missing or invalid device credential")
	}
	return result.Data.UK, result.Data.DeviceUk, nil
}
