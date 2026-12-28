package bybit

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// MainNetBaseURL :
	MainNetBaseURL = "https://api.bybit.com"
	// MainNetBaseURL2 :
	MainNetBaseURL2 = "https://api.bytick.com"
)

// defaultHTTPTimeout limits a whole request, from the connection to the end of the response body.
const defaultHTTPTimeout = 30 * time.Second

// Client :
type Client struct {
	httpClient *http.Client

	// ctx is the context of the requests, see WithContext. nil means context.Background().
	ctx context.Context

	debug  bool
	logger *log.Logger

	baseURL string
	key     string
	secret  string

	// RSA signing support
	useRSA     bool
	privateKey *rsa.PrivateKey

	referer string

	syncTimeDeltaNanoSeconds int64
}

func (c *Client) debugf(format string, v ...any) {
	if c.debug {
		c.logger.Printf(format, v...)
	}
}

func newDefaultHTTPClient() *http.Client {
	return &http.Client{Timeout: defaultHTTPTimeout}
}

// NewClient returns a client of the mainnet. Its requests time out after 30 seconds, use WithHTTPClient to change that.
func NewClient() *Client {
	return &Client{
		httpClient: newDefaultHTTPClient(),

		logger: newDefaultLogger(),

		baseURL: MainNetBaseURL,
	}
}

// WithHTTPClient replaces the HTTP client together with its default timeout.
func (c *Client) WithHTTPClient(httpClient *http.Client) *Client {
	c.httpClient = httpClient

	return c
}

// WithContext returns a copy of the client that sends requests with ctx, which can cancel them or set a deadline.
// Unlike the other With methods, it does not change c, so requests with different contexts can share one client:
//
//	res, err := client.WithContext(ctx).V5().Market().GetKline(param)
//
// SyncServerTime called on the copy does not reach c. Request uses the context of the request it gets and not ctx.
func (c *Client) WithContext(ctx context.Context) *Client {
	client := *c
	client.ctx = ctx

	return &client
}

func (c *Client) requestContext() context.Context {
	if c.ctx == nil {
		return context.Background()
	}
	return c.ctx
}

// WithDebug :
func (c *Client) WithDebug(debug bool) *Client {
	c.debug = debug

	return c
}

// WithLogger :
func (c *Client) WithLogger(logger *log.Logger) *Client {
	c.debug = true
	c.logger = logger

	return c
}

// WithAuth :
func (c *Client) WithAuth(key string, secret string) *Client {
	c.key = key
	c.secret = secret
	c.useRSA = false

	return c
}

// WithAuthRSA sets up authentication using RSA private key
func (c *Client) WithAuthRSA(key string, privateKeyPEM string) *Client {
	c.key = key
	c.useRSA = true

	// Parse the private key
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		panic("failed to parse PEM block containing the private key")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8 format if PKCS1 fails
		parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			panic(fmt.Sprintf("failed to parse private key: %v", err))
		}
		var ok bool
		privateKey, ok = parsedKey.(*rsa.PrivateKey)
		if !ok {
			panic("not an RSA private key")
		}
	}

	c.privateKey = privateKey

	return c
}

// WithBaseURL :
func (c *Client) WithBaseURL(url string) *Client {
	c.baseURL = url

	return c
}

func (c *Client) WithReferer(referer string) *Client {
	c.referer = referer

	return c
}

// Request :
func (c *Client) Request(req *http.Request, dst any) (err error) {
	c.debugf("request: %v", req)
	resp, err := c.httpClient.Do(req)
	c.debugf("response: %v", resp)
	if err != nil {
		return err
	}
	c.debugf("response status code: %v", resp.StatusCode)
	defer func() {
		cerr := resp.Body.Close()
		if err == nil && cerr != nil {
			err = cerr
		}
	}()

	switch {
	case 200 <= resp.StatusCode && resp.StatusCode <= 299:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		if err := checkV5ResponseBody(body); err != nil {
			return err
		}

		if err := json.Unmarshal(body, &dst); err != nil {
			return err
		}

		c.debugf("response body: %v", string(body))
		return nil
	case resp.StatusCode == http.StatusBadRequest:
		return fmt.Errorf("%w: Need to send the request with GET / POST (must be capitalized)%s", ErrBadRequest, readErrorBody(resp.Body))
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("%w: invalid key/secret%s", ErrInvalidRequest, readErrorBody(resp.Body))
	case resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("%w: not permitted%s", ErrForbiddenRequest, readErrorBody(resp.Body))
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: wrong path%s", ErrPathNotFound, readErrorBody(resp.Body))
	default:
		return fmt.Errorf("unexpected status code %d%s", resp.StatusCode, readErrorBody(resp.Body))
	}
}

// maxErrorBodySize limits how much of the response body gets into an error message.
const maxErrorBodySize = 4096

// readErrorBody returns the response body as a suffix for an error message.
func readErrorBody(r io.Reader) string {
	body, err := io.ReadAll(io.LimitReader(r, maxErrorBodySize))
	if err != nil {
		return fmt.Sprintf(", failed to read response body: %v", err)
	}
	if len(body) == 0 {
		return ""
	}
	return fmt.Sprintf(", response body: %s", body)
}

// hasAuth : check has auth key and secret
func (c *Client) hasAuth() bool {
	if c.useRSA {
		return c.key != "" && c.privateKey != nil
	}
	return c.key != "" && c.secret != ""
}

func getV5Signature(
	timestamp int64,
	key string,
	queryString string,
	secret string,
) string {
	val := strconv.FormatInt(timestamp, 10) + key
	val = val + queryString
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(val))
	return hex.EncodeToString(h.Sum(nil))
}

// getV5SignatureRSA generates RSA signature for V5 API
func getV5SignatureRSA(
	timestamp int64,
	key string,
	recvWindow string,
	queryString string,
	privateKey *rsa.PrivateKey,
) string {
	// Build the string to sign: timestamp + api_key + recv_window + queryString
	val := strconv.FormatInt(timestamp, 10) + key + recvWindow + queryString

	// Calculate SHA256 hash
	hashed := sha256.Sum256([]byte(val))

	// Sign with RSA private key using PKCS1v15
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		panic(fmt.Sprintf("failed to sign with RSA: %v", err))
	}

	// Convert to base64 as required by Bybit for RSA signatures
	return base64.StdEncoding.EncodeToString(signature)
}

func getV5SignatureForBody(
	timestamp int64,
	key string,
	body []byte,
	secret string,
) string {
	val := strconv.FormatInt(timestamp, 10) + key
	val = val + string(body)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(val))
	return hex.EncodeToString(h.Sum(nil))
}

// getV5SignatureForBodyRSA generates RSA signature for V5 API POST requests
func getV5SignatureForBodyRSA(
	timestamp int64,
	key string,
	recvWindow string,
	body []byte,
	privateKey *rsa.PrivateKey,
) string {
	// Build the string to sign: timestamp + api_key + recv_window + jsonBodyString
	val := strconv.FormatInt(timestamp, 10) + key + recvWindow + string(body)

	// Calculate SHA256 hash
	hashed := sha256.Sum256([]byte(val))

	// Sign with RSA private key using PKCS1v15
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		panic(fmt.Sprintf("failed to sign with RSA: %v", err))
	}

	// Convert to base64 as required by Bybit for RSA signatures
	return base64.StdEncoding.EncodeToString(signature)
}

func (c *Client) getPublicly(path string, query url.Values, dst any) error {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	u.Path = path
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(c.requestContext(), http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}

	if err := c.Request(req, &dst); err != nil {
		return err
	}

	return nil
}

func (c *Client) getV5Privately(path string, query url.Values, dst any) error {
	if !c.hasAuth() {
		return fmt.Errorf("this is private endpoint, please set api key and secret")
	}

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	u.Path = path
	u.RawQuery = query.Encode()

	timestamp := c.getTimestamp()
	var sign string
	if c.useRSA {
		// For RSA signatures, use recv_window (default 5000ms)
		recvWindow := "5000"
		sign = getV5SignatureRSA(timestamp, c.key, recvWindow, query.Encode(), c.privateKey)
	} else {
		sign = getV5Signature(timestamp, c.key, query.Encode(), c.secret)
	}

	req, err := http.NewRequestWithContext(c.requestContext(), http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-BAPI-API-KEY", c.key)
	req.Header.Set("X-BAPI-TIMESTAMP", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-BAPI-SIGN", sign)
	if c.useRSA {
		req.Header.Set("X-BAPI-SIGN-TYPE", "2")
		req.Header.Set("X-BAPI-RECV-WINDOW", "5000")
	}

	if err := c.Request(req, &dst); err != nil {
		return err
	}

	return nil
}

func (c *Client) postV5JSON(path string, body []byte, dst any) error {
	if !c.hasAuth() {
		return fmt.Errorf("this is private endpoint, please set api key and secret")
	}

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	u.Path = path

	timestamp := c.getTimestamp()
	var sign string
	if c.useRSA {
		// For RSA signatures, use recv_window (default 5000ms)
		recvWindow := "5000"
		sign = getV5SignatureForBodyRSA(timestamp, c.key, recvWindow, body, c.privateKey)
	} else {
		sign = getV5SignatureForBody(timestamp, c.key, body, c.secret)
	}

	req, err := http.NewRequestWithContext(c.requestContext(), http.MethodPost, u.String(), bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-BAPI-API-KEY", c.key)
	req.Header.Set("X-BAPI-TIMESTAMP", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-BAPI-SIGN", sign)
	if c.useRSA {
		req.Header.Set("X-BAPI-SIGN-TYPE", "2")
		req.Header.Set("X-BAPI-RECV-WINDOW", "5000")
	}
	if c.referer != "" {
		req.Header.Set("X-Referer", c.referer)
	}

	if err := c.Request(req, &dst); err != nil {
		return err
	}

	return nil
}

func (c *Client) getTimestamp() int64 {
	return (time.Now().UnixNano() - c.syncTimeDeltaNanoSeconds) / 1000000
}

func (c *Client) updateSyncTimeDelta(
	remoteServerTimeRaw string,
	localTimestampNanoseconds int64,
) error {
	remoteServerTimeNS, err := strconv.ParseInt(remoteServerTimeRaw, 10, 64)
	if err != nil {
		return fmt.Errorf("parse server time: %w", err)
	}

	c.syncTimeDeltaNanoSeconds = localTimestampNanoseconds - remoteServerTimeNS
	return nil
}

func (c *Client) SyncServerTime() error {
	r, err := c.NewTimeService().GetServerTime()
	if err != nil {
		return fmt.Errorf("get server time: %w", err)
	}

	if r.Result.TimeNano == "" {
		return errors.New("server time is empty")
	}

	return c.updateSyncTimeDelta(r.Result.TimeNano, time.Now().UnixNano())
}
