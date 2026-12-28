package bybit

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateSyncTimeDelta(t *testing.T) {
	// given
	c := &Client{}
	remoteServerTimeRaw := "1688721231460000000"
	localTimestampNanoseconds := int64(1688721231560000000)
	expectedNsDelta := int64(100000000)
	recvWindowMs := int64(5000)
	nowTimestampMs := time.Now().UnixMilli()

	// when
	err := c.updateSyncTimeDelta(remoteServerTimeRaw, localTimestampNanoseconds)

	// then
	require.NoError(t, err)
	assert.Equal(t, expectedNsDelta, c.syncTimeDeltaNanoSeconds)

	timestampMsDelta := int64(math.Abs(float64(c.getTimestamp()) - float64(nowTimestampMs)))
	assert.Less(t, timestampMsDelta, recvWindowMs)
}

func TestSyncServerTime(t *testing.T) {
	remote := time.Now().Add(-time.Hour)
	url, got := newV5CaptureServer(t, "/v5/market/time", fmt.Sprintf(
		`{"retCode":0,"retMsg":"OK","result":{"timeSecond":"%d","timeNano":"%d","timeMicro":"%d"},"retExtInfo":{},"time":%d}`,
		remote.Unix(), remote.UnixNano(), remote.UnixMicro(), remote.UnixMilli(),
	))

	c := NewTestClient().WithBaseURL(url)
	require.NoError(t, c.SyncServerTime())

	assert.Equal(t, "/v5/market/time", got.Path)
	assert.InDelta(t, time.Hour, c.syncTimeDeltaNanoSeconds, float64(time.Minute))
}

func TestSyncServerTime_Error(t *testing.T) {
	url, _ := newV5CaptureServer(t, "/v5/market/time", `{"retCode":10016,"retMsg":"Server error.","result":{},"retExtInfo":{},"time":1672025956592}`)

	var errResp *ErrorResponse
	require.ErrorAs(t, NewTestClient().WithBaseURL(url).SyncServerTime(), &errResp)
	assert.Equal(t, 10016, errResp.RetCode)
}
