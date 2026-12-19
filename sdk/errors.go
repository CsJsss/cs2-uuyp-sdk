package uuyp

import (
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrSessionExpired = errors.New("youpin: 登录状态失效，请重新登录 (session expired)")
	ErrRateLimited    = errors.New("youpin: 风控限制，暂时无法访问 (rate limited)")
)

// APIError preserves a business code without logging account or response data.
type APIError struct{ Code int }

func (e *APIError) Error() string {
	if cause := e.Unwrap(); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("uuyp: API code=%d", e.Code)
}
func (e *APIError) Unwrap() error {
	switch e.Code {
	case 84101:
		return ErrSessionExpired
	case 84104:
		return ErrRateLimited
	}
	return nil
}

// CheckCode checks the envelope only. Batch results still require per-item checks.
func CheckCode(code int) error {
	if code == 0 {
		return nil
	}
	return &APIError{Code: code}
}

// ResponseCode reads either spelling used by UUYP without decoding the payload.
func ResponseCode(body []byte) (int, bool) {
	var env struct {
		Upper *int `json:"Code"`
		Lower *int `json:"code"`
	}
	if json.Unmarshal(body, &env) != nil {
		return 0, false
	}
	if env.Upper != nil && *env.Upper != 0 {
		return *env.Upper, true
	}
	if env.Lower != nil {
		return *env.Lower, true
	}
	return 0, env.Upper != nil
}
