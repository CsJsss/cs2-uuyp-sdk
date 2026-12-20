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

	registerPath = "/api/common/ClientInfo/AndroidInfo"
	devicePath   = "/api/deviceW2"
	ukLifetime   = 30 * time.Second
)

// DeviceRequest lets an application use its own transport for device requests.
type DeviceRequest func(ctx context.Context, method, path string, query map[string]string, body []byte, headers http.Header) (int, []byte, error)

// Session belongs to one account and device. Do not copy a Session.
type Session struct {
	token, deviceID string
	send            DeviceRequest
	newCrypt        func() (*uuApiCrypt, error)
	registerMu      sync.Mutex
	registered      bool
	refreshMu       sync.Mutex
	mu              sync.RWMutex
	uk              string
	expires         time.Time
}

// NewSession is for applications that already have an HTTP transport.
// Pass an empty deviceID to generate a new ID for this session.
func NewSession(token, deviceID string, send DeviceRequest) *Session {
	if deviceID == "" {
		deviceID = randomHex(12)
	}
	return &Session{token: strings.TrimSpace(token), deviceID: deviceID, send: send, newCrypt: newUUApiCrypt}
}

func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		panic("uuyp: system randomness unavailable")
	}
	return hex.EncodeToString(buf)
}

func (s *Session) DeviceID() string { return s.deviceID }

// Headers returns a fresh set of device headers. Do not log them.
func (s *Session) Headers() http.Header {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+s.token)
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("User-Agent", "okhttp/3.14.9")
	h.Set("App-Version", AppVersion)
	h.Set("AppType", "4")
	h.Set("deviceType", "1")
	h.Set("package-type", "uuyp")
	h.Set("DeviceToken", s.deviceID)
	h.Set("DeviceId", s.deviceID)
	h.Set("Gameid", "730")
	h.Set("platform", "android")
	if uk := s.cachedUK(); uk != "" {
		h.Set("uk", uk)
	}
	info, _ := json.Marshal(map[string]any{
		"deviceId": s.deviceID, "deviceType": s.deviceID, "hasSteamApp": 1,
		"requestTag": strings.ToUpper(randomHex(16)), "systemName": "Android", "systemVersion": "15",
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

func (s *Session) cachedUK() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if time.Now().Before(s.expires) {
		return s.uk
	}
	return ""
}

// EnsureUK refreshes the short-lived device credential used by balance requests.
func (s *Session) EnsureUK(ctx context.Context) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.cachedUK() != "" {
		return nil
	}
	if s.send == nil {
		return errors.New("uuyp: missing device transport")
	}
	uk, err := s.fetchUK(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.uk, s.expires = uk, time.Now().Add(ukLifetime)
	s.mu.Unlock()
	return nil
}

func (s *Session) fetchUK(ctx context.Context) (string, error) {
	crypt, err := s.newCrypt()
	if err != nil {
		return "", err
	}
	plain, _ := json.Marshal(map[string]string{"iud": randomUUID()})
	data, err := crypt.uuEncrypt(string(plain))
	if err != nil {
		return "", err
	}
	key, err := crypt.getEncryptedAesKey()
	if err != nil {
		return "", err
	}
	payload, _ := json.Marshal(map[string]string{"encryptedData": data, "encryptedAesKey": key})
	status, resp, err := s.send(ctx, http.MethodPost, devicePath, nil, payload, s.Headers())
	if err != nil {
		return "", fmt.Errorf("uuyp device: %w", err)
	}
	if status != http.StatusOK {
		return "", fmt.Errorf("uuyp device: HTTP %d", status)
	}
	decoded, err := crypt.uuDecrypt(string(resp))
	if err != nil {
		return "", errors.New("uuyp: invalid device response")
	}
	var result struct {
		U string `json:"u"`
	}
	if json.Unmarshal([]byte(decoded), &result) != nil || strings.TrimSpace(result.U) == "" || strings.ContainsAny(result.U, "\r\n") {
		return "", errors.New("uuyp: missing or invalid device credential")
	}
	return result.U, nil
}
