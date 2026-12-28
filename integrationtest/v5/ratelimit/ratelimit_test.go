//go:build integrationtestv5ratelimit

package integrationtestv5ratelimit

import (
	"testing"

	"github.com/hirokisan/bybit/v2"
	"github.com/hirokisan/bybit/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetAllRateLimits(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().RateLimit().GetAllRateLimits(bybit.V5GetAllRateLimitsParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-ratelimit-get-all-rate-limits.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetRateLimitCap(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().RateLimit().GetRateLimitCap()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-ratelimit-get-rate-limit-cap.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
