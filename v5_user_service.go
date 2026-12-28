package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/go-querystring/query"
)

// V5UserServiceI :
type V5UserServiceI interface {
	CreateSubUID(param V5CreateSubUIDParam) (*V5CreateSubUIDResponse, error)
	GetSubUIDList() (*V5GetSubUIDListResponse, error)
	CreateSubUIDAPIKey(param V5CreateSubUIDAPIKeyParam) (*V5CreateSubUIDAPIKeyResponse, error)
	GetAPIKey() (*V5APIKeyResponse, error)
	CreateDemoMember() (*V5CreateDemoMemberResponse, error)
	UpdateAPIKey(V5UpdateAPIKeyParam) (*V5UpdateAPIKeyResponse, error)
	UpdateSubUIDAPIKey(V5UpdateSubUIDAPIKeyParam) (*V5UpdateSubUIDAPIKeyResponse, error)
	DeleteAPIKey() (*V5DeleteAPIKeyResponse, error)
	DeleteSubUIDAPIKey(V5DeleteSubUIDAPIKeyParam) (*V5DeleteSubUIDAPIKeyResponse, error)
	GetSubUIDAPIKeys(V5GetSubUIDAPIKeysParam) (*V5GetSubUIDAPIKeysResponse, error)
	GetSubMembers(V5GetSubMembersParam) (*V5GetSubMembersResponse, error)
	GetEscrowSubMembers(V5GetEscrowSubMembersParam) (*V5GetEscrowSubMembersResponse, error)
	DeleteSubUID(V5DeleteSubUIDParam) (*V5DeleteSubUIDResponse, error)
	FreezeSubUID(V5FreezeSubUIDParam) (*V5FreezeSubUIDResponse, error)
	GetMemberType(V5GetMemberTypeParam) (*V5GetMemberTypeResponse, error)
	SignAgreement(V5SignAgreementParam) (*V5SignAgreementResponse, error)
	GetReferralCodes() (*V5GetReferralCodesResponse, error)
	GetFriendReferrals(V5GetFriendReferralsParam) (*V5GetFriendReferralsResponse, error)
	GetAffiliateUserInfo(V5GetAffiliateUserInfoParam) (*V5GetAffiliateUserInfoResponse, error)
}

// V5UserService :
type V5UserService struct {
	client *Client
}

// V5CreateSubUIDParam :
type V5CreateSubUIDParam struct {
	Username   string  `json:"username"`
	MemberType int     `json:"memberType"`
	Password   *string `json:"password,omitempty"`
	Switch     *int    `json:"switch,omitempty"`
	Note       *string `json:"note,omitempty"`
	IsUta      *bool   `json:"isUta,omitempty"`
}

// V5CreateSubUIDResponse :
type V5CreateSubUIDResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateSubUIDResult `json:"result"`
}

// V5CreateSubUIDResult :
type V5CreateSubUIDResult struct {
	UID        string `json:"uid"`
	Username   string `json:"username"`
	MemberType int    `json:"memberType"`
	Status     int    `json:"status"`
	Remark     string `json:"remark"`
}

// V5GetSubUIDListResponse :
type V5GetSubUIDListResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubUIDListResult `json:"result"`
}

// V5GetSubUIDListResult :
type V5GetSubUIDListResult struct {
	SubMembers []V5SubMember `json:"subMembers"`
}

// V5SubMember :
type V5SubMember struct {
	UID         string `json:"uid"`
	Username    string `json:"username"`
	MemberType  int    `json:"memberType"`
	Status      int    `json:"status"`
	AccountMode int    `json:"accountMode"`
	Remark      string `json:"remark"`
}

// V5CreateSubUIDAPIKeyParam :
type V5CreateSubUIDAPIKeyParam struct {
	Subuid      int                      `json:"subuid"`
	ReadOnly    int                      `json:"readOnly"`
	Note        *string                  `json:"note,omitempty"`
	Ips         *string                  `json:"ips,omitempty"`
	Permissions V5APIKeyPermissionsParam `json:"permissions"`
}

// V5APIKeyPermissionsParam :
// A nil slice is not sent. An empty non-nil slice is sent as [], which revokes the permission.
type V5APIKeyPermissionsParam struct {
	ContractTrade []string `json:"ContractTrade"`
	Spot          []string `json:"Spot"`
	Wallet        []string `json:"Wallet"`
	Options       []string `json:"Options"`
	Derivatives   []string `json:"Derivatives"`
	CopyTrading   []string `json:"CopyTrading"`
	BlockTrade    []string `json:"BlockTrade"`
	Exchange      []string `json:"Exchange"`
	NFT           []string `json:"NFT"`
	Earn          []string `json:"Earn"`
	FiatBitPay    []string `json:"FiatBitPay"` // A sub account key with it has to be read only

	// The following permissions are for a master API key only.

	FiatP2P           []string `json:"FiatP2P"`
	FiatConvertBroker []string `json:"FiatConvertBroker"`
	BitCard           []string `json:"BitCard"`
	ByXPost           []string `json:"ByXPost"`
	Affiliate         []string `json:"Affiliate"` // It excludes all other permissions
	Compliance        []string `json:"Compliance"`
}

// MarshalJSON :
func (p V5APIKeyPermissionsParam) MarshalJSON() ([]byte, error) {
	permissions := map[string][]string{
		"ContractTrade":     p.ContractTrade,
		"Spot":              p.Spot,
		"Wallet":            p.Wallet,
		"Options":           p.Options,
		"Derivatives":       p.Derivatives,
		"CopyTrading":       p.CopyTrading,
		"BlockTrade":        p.BlockTrade,
		"Exchange":          p.Exchange,
		"NFT":               p.NFT,
		"Earn":              p.Earn,
		"FiatBitPay":        p.FiatBitPay,
		"FiatP2P":           p.FiatP2P,
		"FiatConvertBroker": p.FiatConvertBroker,
		"BitCard":           p.BitCard,
		"ByXPost":           p.ByXPost,
		"Affiliate":         p.Affiliate,
		"Compliance":        p.Compliance,
	}
	for name, values := range permissions {
		if values == nil {
			delete(permissions, name)
		}
	}
	return json.Marshal(permissions)
}

// V5CreateSubUIDAPIKeyResponse :
type V5CreateSubUIDAPIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateSubUIDAPIKeyResult `json:"result"`
}

// V5CreateSubUIDAPIKeyResult :
type V5CreateSubUIDAPIKeyResult struct {
	ID          string              `json:"id"`
	Note        string              `json:"note"`
	APIKey      string              `json:"apiKey"`
	ReadOnly    int                 `json:"readOnly"`
	Secret      string              `json:"secret"`
	Permissions V5APIKeyPermissions `json:"permissions"`
}

// V5APIKeyPermissions :
type V5APIKeyPermissions struct {
	ContractTrade     []string `json:"ContractTrade"`
	Spot              []string `json:"Spot"`
	Wallet            []string `json:"Wallet"`
	Options           []string `json:"Options"`
	Derivatives       []string `json:"Derivatives"`
	CopyTrading       []string `json:"CopyTrading"`
	BlockTrade        []string `json:"BlockTrade"`
	Exchange          []string `json:"Exchange"`
	NFT               []string `json:"NFT"`
	Earn              []string `json:"Earn"`
	Affiliate         []string `json:"Affiliate"`
	FiatP2P           []string `json:"FiatP2P"`
	FiatBitPay        []string `json:"FiatBitPay"`
	FiatConvertBroker []string `json:"FiatConvertBroker"`
	Compliance        []string `json:"Compliance,omitempty"`
}

// V5APIKeyResponse :
type V5APIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5ApiKeyResult `json:"result"`
}

// V5ApiKeyResult :
type V5ApiKeyResult struct {
	ID          string `json:"id"`
	Note        string `json:"note"`
	APIKey      string `json:"apiKey"`
	ReadOnly    int    `json:"readOnly"`
	Secret      string `json:"secret"`
	Permissions struct {
		ContractTrade     []string `json:"ContractTrade"`
		Spot              []string `json:"Spot"`
		Wallet            []string `json:"Wallet"`
		Options           []string `json:"Options"`
		Derivatives       []string `json:"Derivatives"`
		CopyTrading       []string `json:"CopyTrading"`
		BlockTrade        []string `json:"BlockTrade"`
		Exchange          []string `json:"Exchange"`
		Nft               []string `json:"NFT"`
		Earn              []string `json:"Earn"`
		Affiliate         []string `json:"Affiliate"`
		FiatP2P           []string `json:"FiatP2P"`
		FiatBitPay        []string `json:"FiatBitPay"`
		FiatConvertBroker []string `json:"FiatConvertBroker"`
		BitCard           []string `json:"BitCard"`
		ByXPost           []string `json:"ByXPost"`
		Compliance        []string `json:"Compliance"`
		FiatGlobalPay     []string `json:"FiatGlobalPay"`
	} `json:"permissions"`
	Ips           []string  `json:"ips"`
	Type          int       `json:"type"`
	DeadlineDay   int       `json:"deadlineDay"`
	ExpiredAt     time.Time `json:"expiredAt"`
	CreatedAt     time.Time `json:"createdAt"`
	Unified       int       `json:"unified"`
	Uta           int       `json:"uta"`
	UserID        int       `json:"userID"`
	InviterID     int       `json:"inviterID"`
	VipLevel      string    `json:"vipLevel"`
	MktMakerLevel string    `json:"mktMakerLevel"`
	AffiliateID   int       `json:"affiliateID"`
	RsaPublicKey  string    `json:"rsaPublicKey"`
	IsFixAPI      bool      `json:"isFixApi"`
	IsMaster      bool      `json:"isMaster"`
	ParentUID     string    `json:"parentUid"`
	KycLevel      string    `json:"kycLevel"`
	KycRegion     string    `json:"kycRegion"`
}

// CreateSubUID :
func (s *V5UserService) CreateSubUID(param V5CreateSubUIDParam) (*V5CreateSubUIDResponse, error) {
	var (
		res V5CreateSubUIDResponse
	)

	body, err := json.Marshal(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.postV5JSON("/v5/user/create-sub-member", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetSubUIDList :
func (s *V5UserService) GetSubUIDList() (*V5GetSubUIDListResponse, error) {
	var (
		res V5GetSubUIDListResponse
	)

	if err := s.client.getV5Privately("/v5/user/query-sub-members", url.Values{}, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// CreateSubUIDAPIKey :
func (s *V5UserService) CreateSubUIDAPIKey(param V5CreateSubUIDAPIKeyParam) (*V5CreateSubUIDAPIKeyResponse, error) {
	var (
		res V5CreateSubUIDAPIKeyResponse
	)

	body, err := json.Marshal(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.postV5JSON("/v5/user/create-sub-api", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetAPIKey :
func (s *V5UserService) GetAPIKey() (*V5APIKeyResponse, error) {
	var (
		res V5APIKeyResponse
	)

	if err := s.client.getV5Privately("/v5/user/query-api", url.Values{}, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CreateDemoMemberResponse :
type V5CreateDemoMemberResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateDemoMemberResult `json:"result"`
}

// V5CreateDemoMemberResult :
type V5CreateDemoMemberResult struct {
	SubMemberID string `json:"subMemberId"` // UID of the demo account
}

// CreateDemoMember : Create Demo Account
// It works on the mainnet with an API key of the production master account.
// Create an API key for the demo account with CreateSubUIDAPIKey.
func (s *V5UserService) CreateDemoMember() (*V5CreateDemoMemberResponse, error) {
	var res V5CreateDemoMemberResponse

	if err := s.client.postV5JSON("/v5/user/create-demo-member", []byte("{}"), &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5UpdateAPIKeyParam :
type V5UpdateAPIKeyParam struct {
	ReadOnly    *int                      `json:"readOnly,omitempty"`    // 0 (default): read and write, 1: read only
	Permissions *V5APIKeyPermissionsParam `json:"permissions,omitempty"` // Not changed if nil. Otherwise include the permissions that have to stay
}

// V5UpdateAPIKeyResponse :
type V5UpdateAPIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5UpdateAPIKeyResult `json:"result"`
}

// V5UpdateAPIKeyResult :
type V5UpdateAPIKeyResult struct {
	ID          string              `json:"id"`
	Note        string              `json:"note"`
	APIKey      string              `json:"apiKey"`
	ReadOnly    int                 `json:"readOnly"` // 0: read and write, 1: read only
	Secret      string              `json:"secret"`   // Always empty
	Permissions V5APIKeyPermissions `json:"permissions"`
	IPs         []string            `json:"ips"`
}

// UpdateAPIKey : Modify Master API Key
// It changes the master API key that signs the request.
func (s *V5UserService) UpdateAPIKey(param V5UpdateAPIKeyParam) (*V5UpdateAPIKeyResponse, error) {
	var res V5UpdateAPIKeyResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/update-api", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5UpdateSubUIDAPIKeyParam :
type V5UpdateSubUIDAPIKeyParam struct {
	APIKey      *string                   `json:"apikey,omitempty"`      // Required with the master API key. Without it the API key of the request itself is changed
	ReadOnly    *int                      `json:"readOnly,omitempty"`    // 0 (default): read and write, 1: read only
	IPs         *string                   `json:"ips,omitempty"`         // Comma separated IPs. "*" or no value: any IP, such a key expires in 90 days
	Permissions *V5APIKeyPermissionsParam `json:"permissions,omitempty"` // Not changed if nil. Otherwise include the permissions that have to stay
}

// V5UpdateSubUIDAPIKeyResponse :
type V5UpdateSubUIDAPIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5UpdateSubUIDAPIKeyResult `json:"result"`
}

// V5UpdateSubUIDAPIKeyResult :
type V5UpdateSubUIDAPIKeyResult struct {
	ID          string              `json:"id"`
	Note        string              `json:"note"`
	APIKey      string              `json:"apiKey"`
	ReadOnly    int                 `json:"readOnly"` // 0: read and write, 1: read only
	Secret      string              `json:"secret"`   // Always empty
	Permissions V5APIKeyPermissions `json:"permissions"`
	IPs         []string            `json:"ips"`
}

// UpdateSubUIDAPIKey : Modify Sub API Key
func (s *V5UserService) UpdateSubUIDAPIKey(param V5UpdateSubUIDAPIKeyParam) (*V5UpdateSubUIDAPIKeyResponse, error) {
	var res V5UpdateSubUIDAPIKeyResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/update-sub-api", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5DeleteAPIKeyResponse :
type V5DeleteAPIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// DeleteAPIKey : Delete Master API Key
// It deletes the master API key that signs the request: the key is invalid immediately.
func (s *V5UserService) DeleteAPIKey() (*V5DeleteAPIKeyResponse, error) {
	var res V5DeleteAPIKeyResponse

	if err := s.client.postV5JSON("/v5/user/delete-api", []byte("{}"), &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5DeleteSubUIDAPIKeyParam :
type V5DeleteSubUIDAPIKeyParam struct {
	APIKey *string `json:"apikey,omitempty"` // Required with the master API key. Without it the API key of the request itself is deleted
}

// V5DeleteSubUIDAPIKeyResponse :
type V5DeleteSubUIDAPIKeyResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// DeleteSubUIDAPIKey : Delete Sub API Key
// The deleted key is invalid immediately.
func (s *V5UserService) DeleteSubUIDAPIKey(param V5DeleteSubUIDAPIKeyParam) (*V5DeleteSubUIDAPIKeyResponse, error) {
	var res V5DeleteSubUIDAPIKeyResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/delete-sub-api", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSubUIDAPIKeysParam :
type V5GetSubUIDAPIKeysParam struct {
	SubMemberID string `url:"subMemberId"` // Sub UID

	Limit  *int    `url:"limit,omitempty"` // Limit for data size per page. [1, 20]. Default: 20
	Cursor *string `url:"cursor,omitempty"`
}

// V5GetSubUIDAPIKeysResponse :
type V5GetSubUIDAPIKeysResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubUIDAPIKeysResult `json:"result"`
}

// V5GetSubUIDAPIKeysResult :
type V5GetSubUIDAPIKeysResult struct {
	List           []V5GetSubUIDAPIKeysItem `json:"result"`
	NextPageCursor string                   `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetSubUIDAPIKeysItem :
type V5GetSubUIDAPIKeysItem struct {
	ID          string              `json:"id"`
	IPs         []string            `json:"ips"`
	APIKey      string              `json:"apiKey"`
	Note        string              `json:"note"`
	Status      int                 `json:"status"`    // 1: permanent, 2: expired, 3: within the validity period, 4: expires in less than 7 days
	ExpiredAt   string              `json:"expiredAt"` // Only for a key with no IP bound or after a password change
	CreatedAt   string              `json:"createdAt"`
	Type        int                 `json:"type"` // 1: personal, 2: connected to a third-party app
	Permissions V5APIKeyPermissions `json:"permissions"`
	Secret      string              `json:"secret"` // Always masked
	ReadOnly    bool                `json:"readOnly"`
	DeadlineDay int                 `json:"deadlineDay"` // Remaining valid days. Only for a key with no IP bound or after a password change
	Flag        string              `json:"flag"`        // For example hmac
}

// GetSubUIDAPIKeys : Get Sub Account All API Keys
// It works with the master API key only.
func (s *V5UserService) GetSubUIDAPIKeys(param V5GetSubUIDAPIKeysParam) (*V5GetSubUIDAPIKeysResponse, error) {
	var res V5GetSubUIDAPIKeysResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/sub-apikeys", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSubMembersParam :
type V5GetSubMembersParam struct {
	PageSize   *int    `url:"pageSize,omitempty"` // Up to 100
	NextCursor *string `url:"nextCursor,omitempty"`
}

// V5GetSubMembersResponse :
type V5GetSubMembersResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubMembersResult `json:"result"`
}

// V5GetSubMembersResult :
type V5GetSubMembersResult struct {
	SubMembers []V5SubMember `json:"subMembers"`
	NextCursor string        `json:"nextCursor"` // "0" means no more pages
}

// GetSubMembers : Get Sub UID List (Unlimited)
// Unlike GetSubUIDList, it has pages, for accounts with more than 10 000 sub accounts.
func (s *V5UserService) GetSubMembers(param V5GetSubMembersParam) (*V5GetSubMembersResponse, error) {
	var res V5GetSubMembersResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/submembers", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetEscrowSubMembersParam :
type V5GetEscrowSubMembersParam struct {
	PageSize   *int    `url:"pageSize,omitempty"` // Up to 100
	NextCursor *string `url:"nextCursor,omitempty"`
}

// V5GetEscrowSubMembersResponse :
type V5GetEscrowSubMembersResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetEscrowSubMembersResult `json:"result"`
}

// V5GetEscrowSubMembersResult :
type V5GetEscrowSubMembersResult struct {
	SubMembers []V5SubMember `json:"subMembers"`
	NextCursor string        `json:"nextCursor"` // "0" means no more pages
}

// GetEscrowSubMembers : Get Fund Custodial Sub Acct
// It returns the fund custodial sub accounts of an institutional client.
func (s *V5UserService) GetEscrowSubMembers(param V5GetEscrowSubMembersParam) (*V5GetEscrowSubMembersResponse, error) {
	var res V5GetEscrowSubMembersResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/escrow_sub_members", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5DeleteSubUIDParam :
type V5DeleteSubUIDParam struct {
	SubMemberID string `json:"subMemberId"` // Sub UID
}

// V5DeleteSubUIDResponse :
type V5DeleteSubUIDResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// DeleteSubUID : Delete Sub UID
// A sub account with a balance above 0.001 USDT cannot be deleted.
func (s *V5UserService) DeleteSubUID(param V5DeleteSubUIDParam) (*V5DeleteSubUIDResponse, error) {
	var res V5DeleteSubUIDResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/del-submember", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5FreezeSubUIDParam :
type V5FreezeSubUIDParam struct {
	Subuid int `json:"subuid"`
	Frozen int `json:"frozen"`
}

// V5FreezeSubUIDResponse :
type V5FreezeSubUIDResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// FreezeSubUID : Freeze Sub UID
func (s *V5UserService) FreezeSubUID(param V5FreezeSubUIDParam) (*V5FreezeSubUIDResponse, error) {
	var res V5FreezeSubUIDResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/frozen-sub-member", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetMemberTypeParam :
type V5GetMemberTypeParam struct {
	MemberIDs []string `url:"memberIds,comma,omitempty"` // Sub UIDs, up to 200, with the master API key only. The master UID is always in the response
}

// V5GetMemberTypeResponse :
type V5GetMemberTypeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMemberTypeResult `json:"result"`
}

// V5GetMemberTypeResult :
type V5GetMemberTypeResult struct {
	Accounts []V5MemberType `json:"accounts"`
}

// V5MemberType :
type V5MemberType struct {
	UID          string          `json:"uid"`
	AccountTypes []AccountTypeV5 `json:"accountType"`
}

// GetMemberType : Get UID Wallet Type
func (s *V5UserService) GetMemberType(param V5GetMemberTypeParam) (*V5GetMemberTypeResponse, error) {
	var res V5GetMemberTypeResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/get-member-type", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SignAgreementParam :
type V5SignAgreementParam struct {
	Agree bool `json:"agree"` // Must be true

	Category   *int `json:"category,omitempty"`   // 2: metals (XAU and XAG) and stock perps, 3: crude oil. New values are added to CategoryV2 only
	CategoryV2 *int `json:"categoryV2,omitempty"` // 1: metals (XAU and XAG) and stock perps, 2: crude oil
}

func (p V5SignAgreementParam) validate() error {
	if p.Category == nil && p.CategoryV2 == nil {
		return errors.New("category or categoryV2 is required")
	}
	return nil
}

// V5SignAgreementResponse :
type V5SignAgreementResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SignAgreement : Sign Agreement
// The agreement is required to trade commodity contracts. The master account signs it for all its sub accounts.
func (s *V5UserService) SignAgreement(param V5SignAgreementParam) (*V5SignAgreementResponse, error) {
	var res V5SignAgreementResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/user/agreement", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetReferralCodesResponse :
type V5GetReferralCodesResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetReferralCodesResult `json:"result"`
}

// V5GetReferralCodesResult :
type V5GetReferralCodesResult struct {
	ReferralCodes []V5ReferralCode `json:"referralCodes"`
}

// V5ReferralCode :
type V5ReferralCode struct {
	Code  string `json:"referralCode"`
	Link  string `json:"referralLink"`
	Scene int    `json:"scene"` // 1: affiliate, 2: friend
}

// GetReferralCodes : Get Referral Code
func (s *V5UserService) GetReferralCodes() (*V5GetReferralCodesResponse, error) {
	var res V5GetReferralCodesResponse

	if err := s.client.getV5Privately("/v5/user/invitation/code", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFriendReferralsParam :
type V5GetFriendReferralsParam struct {
	Status *int    `url:"status,omitempty"` // 0: alive, 1: invalid
	Size   *int    `url:"size,omitempty"`   // Page size. Up to 100. Default: 20
	Cursor *string `url:"cursor,omitempty"`
}

// V5GetFriendReferralsResponse :
type V5GetFriendReferralsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFriendReferralsResult `json:"result"`
}

// V5GetFriendReferralsResult :
type V5GetFriendReferralsResult struct {
	NextCursor string             `json:"nextCursor"`
	Records    []V5FriendReferral `json:"records"`
}

// V5FriendReferral :
type V5FriendReferral struct {
	ID         string `json:"id"`
	InviteeUID string `json:"inviteeUid"` // Invitee userID
	Status     int    `json:"status"`     // 0: alive, 1: invalid
	CreatedAt  string `json:"createdAt"`  // Timestamp in seconds
	UpdatedAt  string `json:"updatedAt"`  // Timestamp in seconds
}

// GetFriendReferrals : Get Friend Referrals
func (s *V5UserService) GetFriendReferrals(param V5GetFriendReferralsParam) (*V5GetFriendReferralsResponse, error) {
	var res V5GetFriendReferralsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/invitation/referrals", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAffiliateUserInfoParam :
type V5GetAffiliateUserInfoParam struct {
	UID string `url:"uid"` // Master UID of the client

	Coin     *Coin `url:"coin,omitempty"`
	Business *int  `url:"business,omitempty"` // 1: derivatives, 2: spot, 3: ByFi, 4: USDC, 5: options
}

// V5GetAffiliateUserInfoResponse :
type V5GetAffiliateUserInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAffiliateUserInfoResult `json:"result"`
}

// V5GetAffiliateUserInfoResult :
type V5GetAffiliateUserInfoResult struct {
	UID                  string          `json:"uid"`
	VipLevel             string          `json:"vipLevel"`            // 0: no VIP, 99: VVIP
	TakerVol30Day        string          `json:"takerVol30Day"`       // In USDT
	MakerVol30Day        string          `json:"makerVol30Day"`       // In USDT
	TradeVol30Day        string          `json:"tradeVol30Day"`       // In USDT
	DepositAmount30Day   string          `json:"depositAmount30Day"`  // In USDT
	TakerVol365Day       string          `json:"takerVol365Day"`      // In USDT, since the client was referred
	MakerVol365Day       string          `json:"makerVol365Day"`      // In USDT, since the client was referred
	TradeVol365Day       string          `json:"tradeVol365Day"`      // In USDT, since the client was referred
	DepositAmount365Day  string          `json:"depositAmount365Day"` // In USDT, since the client was referred
	TotalWalletBalance   string          `json:"totalWalletBalance"`  // 1: less than 100 USDT, 2: [100, 250), 3: [250, 500), 4: from 500 USDT
	DepositUpdateTime    string          `json:"depositUpdateTime"`   // For example 2026-02-04 00:00:00
	VolUpdateTime        string          `json:"volUpdateTime"`       // For example 2026-02-04 00:00:00
	KYCLevel             int             `json:"KycLevel"`
	TradfiTradeVol30Day  string          `json:"tradfiTradeVol30Day"`  // In USDT
	TradfiTradeVol365Day string          `json:"tradfiTradeVol365Day"` // In USDT
	Commissions30Day     map[Coin]string `json:"commissions30Day"`
	Commissions365Day    map[Coin]string `json:"commissions365Day"`
	PaySendAmount30Day   string          `json:"paySendAmount30Day"`
	PayFTT               string          `json:"payFtt"`  // First Bybit Pay transaction amount
	CardFTT              string          `json:"cardFtt"` // First card transaction amount
}

// GetAffiliateUserInfo : Get Affiliate User Info
// It needs the master API key of an affiliate with the Affiliate permission only.
func (s *V5UserService) GetAffiliateUserInfo(param V5GetAffiliateUserInfoParam) (*V5GetAffiliateUserInfoResponse, error) {
	var res V5GetAffiliateUserInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/user/aff-customer-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
