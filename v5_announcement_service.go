package bybit

import (
	"github.com/google/go-querystring/query"
)

// V5AnnouncementServiceI :
type V5AnnouncementServiceI interface {
	GetAnnouncements(V5GetAnnouncementsParam) (*V5GetAnnouncementsResponse, error)
}

// V5AnnouncementService :
type V5AnnouncementService struct {
	client *Client
}

// V5GetAnnouncementsParam :
type V5GetAnnouncementsParam struct {
	Locale string `url:"locale"` // For example en-US or uk-UA

	Type  *AnnouncementTypeV5 `url:"type,omitempty"`
	Tag   *string             `url:"tag,omitempty"`   // For example Spot or Derivatives
	Page  *int                `url:"page,omitempty"`  // Page number
	Limit *int                `url:"limit,omitempty"` // Limit for data size per page
}

// V5GetAnnouncementsResponse :
type V5GetAnnouncementsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAnnouncementsResult `json:"result"`
}

// V5GetAnnouncementsResult :
type V5GetAnnouncementsResult struct {
	Total int              `json:"total"`
	List  []V5Announcement `json:"list"`
}

// V5Announcement :
type V5Announcement struct {
	Title              string                 `json:"title"`
	Description        string                 `json:"description"`
	Type               V5AnnouncementTypeInfo `json:"type"`
	Tags               []string               `json:"tags"`
	URL                string                 `json:"url"`
	DateTimestamp      int64                  `json:"dateTimestamp"`      // Timestamp (ms) set by the author
	StartDataTimestamp int64                  `json:"startDataTimestamp"` // The start timestamp (ms) of the event, only valid when list.type.key == "latestactivities"
	EndDataTimestamp   int64                  `json:"endDataTimestamp"`   // The end timestamp (ms) of the event, only valid when list.type.key == "latestactivities"
	PublishTime        int64                  `json:"publishTime"`        // Timestamp (ms)
	StartDateTimestamp int64                  `json:"startDateTimestamp"` // Start of the event (ms), for latest_activities only
	EndDateTimestamp   int64                  `json:"endDateTimestamp"`   // End of the event (ms), for latest_activities only
}

// V5AnnouncementTypeInfo :
type V5AnnouncementTypeInfo struct {
	Title string             `json:"title"`
	Key   AnnouncementTypeV5 `json:"key"`
}

// GetAnnouncements : Get Announcement
func (s *V5AnnouncementService) GetAnnouncements(param V5GetAnnouncementsParam) (*V5GetAnnouncementsResponse, error) {
	var res V5GetAnnouncementsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/announcements/index", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
