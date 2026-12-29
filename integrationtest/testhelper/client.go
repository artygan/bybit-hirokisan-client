package testhelper

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Credentials returns the API key and secret of the demo trading account.
func Credentials(t *testing.T) (key, secret string) {
	t.Helper()

	key, secret = os.Getenv("BYBIT_TEST_KEY"), os.Getenv("BYBIT_TEST_SECRET")
	if key == "" || secret == "" {
		t.Fatal("need BYBIT_TEST_KEY and BYBIT_TEST_SECRET of a demo trading account as environment variables")
	}

	return key, secret
}

// NewClient returns a client of the demo trading account.
func NewClient(t *testing.T) *bybit.Client {
	t.Helper()

	return NewPublicClient().WithAuth(Credentials(t))
}

// NewPublicClient returns a client for the endpoints which need no authentication.
func NewPublicClient() *bybit.Client {
	return bybit.NewClient().WithBaseURL(bybit.DemoBaseURL).WithHTTPClient(&http.Client{
		Timeout:   30 * time.Second,
		Transport: recorder{},
	})
}

// lastResult is the raw result of the last response, for Compare. The tests of a package run one after another.
var lastResult json.RawMessage

// recorder keeps the result of each response in lastResult.
type recorder struct{}

// RoundTrip :
func (recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	lastResult = nil

	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var envelope struct {
		Result json.RawMessage `json:"result"`
	}
	if json.Unmarshal(body, &envelope) == nil { // the body of an HTTP error is not JSON
		lastResult = envelope.Result
	}

	resp.Body = io.NopCloser(bytes.NewReader(body))

	return resp, nil
}

// SkipNotInDemo skips the test if err says that demo trading does not serve the endpoint. Use it only for the endpoints
// which are not in the list of docs/bybit/docs/v5/demo.mdx: for the others these errors are real failures.
func SkipNotInDemo(t *testing.T, err error) {
	t.Helper()

	if errors.Is(err, bybit.ErrPathNotFound) {
		t.Skipf("not available in demo trading: %v", err)
	}

	var errResp *bybit.ErrorResponse
	if !errors.As(err, &errResp) {
		return
	}

	switch errResp.RetCode {
	case 10032, // demo trading is not supported
		10005, // permission denied: a demo key can not have the wallet permissions
		10016: // internal error, the answer of set-collateral-switch-batch to any request
		t.Skipf("not available in demo trading: %v", err)
	}
}

// OpenPosition buys qty of BTCUSDT perpetual at the market price and sells it at the end of the test.
func OpenPosition(t *testing.T, client *bybit.Client, qty string) {
	t.Helper()

	param := bybit.V5CreateOrderParam{
		Category:  bybit.CategoryV5Linear,
		Symbol:    bybit.SymbolV5BTCUSDT,
		Side:      bybit.SideBuy,
		OrderType: bybit.OrderTypeMarket,
		Qty:       qty,
	}
	_, err := client.V5().Order().CreateOrder(param)
	require.NoError(t, err)

	t.Cleanup(func() {
		param.Side = bybit.SideSell
		param.ReduceOnly = new(true)
		_, err := client.V5().Order().CreateOrder(param)
		assert.NoError(t, err)
	})
}

// optionTick is a multiple of the price steps of the BTC options.
const optionTick = 5

// OpenOptionPosition buys 0.01 of a BTC option and sells it at the end of the test.
func OpenOptionPosition(t *testing.T, client *bybit.Client) {
	t.Helper()

	tickers := func(param bybit.V5GetTickersParam) ([]optionQuote, error) {
		param.Category = bybit.CategoryV5Option

		res, err := client.V5().Market().GetTickers(param)
		if err != nil {
			return nil, err
		}

		quotes := make([]optionQuote, len(res.Result.Option.List))
		for i := range res.Result.Option.List {
			ticker := &res.Result.Option.List[i]
			quotes[i].symbol = ticker.Symbol
			quotes[i].bid, _ = strconv.ParseFloat(ticker.Bid1Price, 64)
			quotes[i].ask, _ = strconv.ParseFloat(ticker.Ask1Price, 64)
		}

		return quotes, nil
	}

	quotes, err := tickers(bybit.V5GetTickersParam{BaseCoin: new(bybit.CoinBTC)})
	require.NoError(t, err)

	// The option with the smallest spread among those that are not almost worthless: it can be sold back.
	var option optionQuote

	for _, quote := range quotes {
		if quote.bid >= 4*optionTick && quote.ask >= quote.bid && (option.symbol == "" || quote.spread() < option.spread()) {
			option = quote
		}
	}

	require.NotEmpty(t, option.symbol, "no option to buy")

	// Not a market order: Bybit rounds its price to a step that may be on the wrong side of the best one.
	order := func(side bybit.Side, price float64) error {
		_, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
			Category:    bybit.CategoryV5Option,
			Symbol:      option.symbol,
			Side:        side,
			OrderType:   bybit.OrderTypeLimit,
			TimeInForce: new(bybit.TimeInForceIOC),
			Price:       new(strconv.FormatFloat(price, 'f', -1, 64)),
			Qty:         "0.01",
			ReduceOnly:  new(side == bybit.SideSell),
			OrderLinkID: new("test" + strconv.FormatInt(time.Now().UnixNano(), 10)), // required for options
		})

		return err
	}

	require.NoError(t, order(bybit.SideBuy, math.Ceil(option.ask/optionTick)*optionTick))

	t.Cleanup(func() {
		// Bybit accepts an order and cancels it later if nobody buys: make sure that the position is closed.
		assert.Eventually(t, func() bool {
			res, err := client.V5().Position().GetPositionInfo(bybit.V5GetPositionInfoParam{
				Category: bybit.CategoryV5Option,
				Symbol:   &option.symbol,
			})
			if err != nil {
				return false
			}

			if len(res.Result.List) == 0 {
				return true
			}

			quotes, err := tickers(bybit.V5GetTickersParam{Symbol: &option.symbol})
			if err != nil {
				return false
			}

			for _, quote := range quotes {
				_ = order(bybit.SideSell, math.Floor(quote.bid/optionTick)*optionTick)
			}

			return false
		}, 10*time.Second, 500*time.Millisecond, "the position of %s is still open", option.symbol)
	})
}

// optionQuote is the best prices of an option.
type optionQuote struct {
	symbol   bybit.SymbolV5
	bid, ask float64
}

func (q optionQuote) spread() float64 {
	return q.ask - q.bid
}
