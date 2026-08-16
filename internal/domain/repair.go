package domain

import "time"

type RepairVisibility string

const (
	VisibilityPublic    RepairVisibility = "public"
	VisibilityCommunity RepairVisibility = "community"
	VisibilityPrivate   RepairVisibility = "private"
)

type RepairStatus string

const (
	RepairDraft     RepairStatus = "draft"
	RepairPublished RepairStatus = "published"
	RepairArchived  RepairStatus = "archived"
)

type Repair struct {
	ID          string         `json:"id"`
	CommunityID string         `json:"community_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  RepairVisibility `json:"visibility"`
	Status      RepairStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	RepairID    string    `json:"repair_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Repair) CanTransition(to RepairStatus) bool {
	switch c.Status {
	case RepairDraft:
		return to == RepairPublished || to == RepairArchived
	case RepairPublished:
		return to == RepairArchived || to == RepairDraft
	case RepairArchived:
		return to == RepairDraft
	default:
		return false
	}
}

func CanViewRepair(actor User, repair Repair, member *Membership) bool {
	if actor.Status != UserActive || repair.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if repair.CreatorID == actor.ID || repair.AssigneeID == actor.ID {
		return true
	}
	switch repair.Visibility {
	case VisibilityPublic:
		return repair.Status == RepairPublished
	case VisibilityCommunity:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditRepair(actor User, repair Repair, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == repair.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
