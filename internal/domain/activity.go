package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	CommunityID string         `json:"community_id"`
	ActorID     string         `json:"actor_id"`
	RepairID      string         `json:"repair_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	CommunityID string         `json:"community_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Communities    int            `json:"active_communities"`
	Published     int            `json:"published_repairs"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleRepairs  int            `json:"visible_repairs"`
	PrivateHidden int            `json:"-"`
}
