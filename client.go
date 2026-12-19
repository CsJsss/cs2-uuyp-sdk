// Package uuyp provides a device-aware client for the UUYP CS2 API.
package uuyp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	api "github.com/CsJsss/cs2-uuyp-sdk/generated/go"
)

// Client exposes the generated services and shares one session between them.
type Client struct {
	*api.APIClient
	session *Session
}

// DeviceID is the value used for the Sessionid field in business requests.
func (c *Client) DeviceID() string { return c.session.DeviceID() }

type options struct {
	token, deviceID, baseURL string
	http                     *http.Client
}

type Option func(*options)

func WithToken(token string) Option             { return func(o *options) { o.token = strings.TrimSpace(token) } }
func WithDeviceID(id string) Option             { return func(o *options) { o.deviceID = id } }
func WithHTTPClient(client *http.Client) Option { return func(o *options) { o.http = client } }

// WithBaseURL sets the trusted server origin. Plain HTTP is allowed only on loopback.
func WithBaseURL(origin string) Option { return func(o *options) { o.baseURL = origin } }

// New creates a client without sending requests. Device registration is lazy.
// The client never follows redirects or retries a failed operation.
func New(opts ...Option) (*Client, error) {
	cfg := api.NewConfiguration()
	o := options{baseURL: cfg.Servers[0].URL}
	for _, apply := range opts {
		apply(&o)
	}
	if o.token == "" || strings.ContainsAny(o.token+o.deviceID, "\r\n") {
		return nil, errors.New("uuyp: invalid token or device ID")
	}
	u, err := url.Parse(o.baseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("uuyp: expected a server origin")
	}
	local := u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return nil, errors.New("uuyp: HTTPS required")
	}
	u.Path = ""
	// Leave the caller's client unchanged. Registration uses the same jar and
	// underlying transport, bypassing only the session middleware.
	httpClient := http.Client{Timeout: 30 * time.Second}
	if o.http != nil {
		httpClient = *o.http
	}
	if httpClient.Transport == nil {
		httpClient.Transport = http.DefaultTransport
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	t := &sessionTransport{origin: u.String(), base: httpClient}
	t.session = NewSession(o.token, o.deviceID, t.sendDevice)
	httpClient.Transport = t
	cfg.HTTPClient = &httpClient
	cfg.Servers[0].URL = t.origin
	return &Client{APIClient: api.NewAPIClient(cfg), session: t.session}, nil
}

type sessionTransport struct {
	origin  string
	base    http.Client
	session *Session
}

func (t *sessionTransport) sendDevice(ctx context.Context, method, path string, query map[string]string, body []byte, headers http.Header) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, t.origin+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	q := req.URL.Query()
	for k, v := range query {
		q.Set(k, v)
	}
	req.URL.RawQuery = q.Encode()
	req.Header = headers
	resp, err := t.base.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, nil, ctx.Err()
		}
		return 0, nil, errors.New("uuyp: device request failed")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, raw, err
}

func (t *sessionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme+"://"+req.URL.Host != t.origin || req.URL.User != nil || (req.Host != "" && req.Host != req.URL.Host) {
		return nil, reject(req, errors.New("uuyp: refusing to send credentials to another origin"))
	}
	if err := t.session.Register(req.Context()); err != nil {
		return nil, reject(req, err)
	}
	balance := req.URL.Path == api.OpGetBalance().Path
	if balance {
		if err := t.session.EnsureUK(req.Context()); err != nil {
			return nil, reject(req, err)
		}
	}
	out := req.Clone(req.Context())
	for key, values := range t.session.Headers() {
		out.Header[key] = values
	}
	resp, err := t.base.Transport.RoundTrip(out)
	if err != nil || !balance || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	// The balance endpoint may return data as a JSON-encoded string.
	if err := normalizeBalance(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func reject(req *http.Request, err error) error {
	if req.Body != nil {
		req.Body.Close()
	}
	return err
}

func normalizeBalance(resp *http.Response) error {
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if data := fields["data"]; len(data) > 0 && data[0] == '"' {
		var encoded string
		if err = json.Unmarshal(data, &encoded); err != nil {
			return err
		}
		fields["data"] = json.RawMessage(encoded)
		raw, err = json.Marshal(fields)
		if err != nil {
			return errors.New("uuyp: invalid balance data")
		}
		resp.ContentLength = int64(len(raw))
		resp.Header.Set("Content-Length", fmt.Sprint(len(raw)))
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	return nil
}
