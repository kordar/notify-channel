package notifychannel

import "context"

// NameInApp 站内信渠道名（由业务宿主 / message 模块实现，非本库提供）。
const NameInApp = "inapp"

// Channel 单一投递渠道。业务编排依赖本接口；钉钉/微信等实现可独立发版。
type Channel interface {
	Name() string
	Send(ctx context.Context, job Job) (Result, error)
}

// Job 已解析用户后的投递任务（不含受众解析语义）。
type Job struct {
	EventKey string         `json:"event_key,omitempty"`
	Title    string         `json:"title"`
	Content  string         `json:"content"`
	Source   string         `json:"source,omitempty"`
	SourceID string         `json:"source_id,omitempty"`
	LinkURL  string         `json:"link_url,omitempty"`
	LinkText string         `json:"link_text,omitempty"`
	Vars     map[string]any `json:"vars,omitempty"`
	UserIDs  []int64        `json:"user_ids"`
}

// Result 单渠道投递结果。
type Result struct {
	OK    bool   `json:"ok"`
	RefID int64  `json:"ref_id,omitempty"` // 站内信为 message_id
	Error string `json:"error,omitempty"`
}
