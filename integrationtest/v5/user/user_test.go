//go:build integrationtestv5user

package integrationtestv5user

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetAPIKey(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().User().GetAPIKey()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-user-get-api-key.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSubMembers(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().User().GetSubMembers(bybit.V5GetSubMembersParam{
		PageSize: new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-user-get-sub-members.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMemberType(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().User().GetMemberType(bybit.V5GetMemberTypeParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-user-get-member-type.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetReferralCodes(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().User().GetReferralCodes()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-user-get-referral-codes.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFriendReferrals(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().User().GetFriendReferrals(bybit.V5GetFriendReferralsParam{
		Size: new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-user-get-friend-referrals.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
