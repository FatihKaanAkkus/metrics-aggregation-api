package interfaces

type Event struct {
	EventName  string                 `json:"event_name" validate:"required"`
	Channel    string                 `json:"channel"`
	CampaignID string                 `json:"campaign_id"`
	UserID     string                 `json:"user_id" validate:"required"`
	Timestamp  int64                  `json:"timestamp" validate:"required,gt=0"`
	Tags       []string               `json:"tags"`
	Metadata   map[string]interface{} `json:"metadata"`
}
