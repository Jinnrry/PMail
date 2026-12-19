package dto

import "encoding/json"

type SearchTag struct {
	Unread         bool `json:"unread,omitempty"`
	HasAttachments bool `json:"has_attachments,omitempty"`
	Starred        bool `json:"starred,omitempty"`
	OldestFirst    bool `json:"oldest_first,omitempty"`
	Type           int8 `json:"type"`     // -1 不限
	Status         int8 `json:"status"`   // -1 不限
	GroupId        int  `json:"group_id"` // -1 不限
}

func (t SearchTag) ToString() string {
	data, _ := json.Marshal(t)
	return string(data)
}
