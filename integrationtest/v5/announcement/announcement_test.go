//go:build integrationtestv5announcement

package integrationtestv5announcement

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetAnnouncements(t *testing.T) {
	client := bybit.NewTestClient()
	res, err := client.V5().Announcement().GetAnnouncements(bybit.V5GetAnnouncementsParam{
		Locale: "en-US",
		Limit:  new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-announcement-get-announcements.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
