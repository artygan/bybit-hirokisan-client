//go:build integrationtestv5announcement

package integrationtestv5announcement

import (
	"testing"

	"github.com/hirokisan/bybit/v2"
	"github.com/hirokisan/bybit/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetAnnouncements(t *testing.T) {
	client := bybit.NewTestClient()
	res, err := client.V5().Announcement().GetAnnouncements(bybit.V5GetAnnouncementsParam{
		Locale: "en-US",
		Limit:  testhelper.Ptr(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-announcement-get-announcements.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
