package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry018/internal/domain"
)

type RepairService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateRepairInput struct {
	CommunityID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.RepairVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewRepairService(repo Repository, clock Clock, ids IDGenerator) *RepairService {
	return &RepairService{repo: repo, clock: clock, ids: ids}
}

func (s *RepairService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateRepairInput, meta RequestMeta) (domain.Repair, error) {
	member, err := s.repo.Membership(ctx, in.CommunityID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Repair{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Repair{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.CommunityID, actorID, "repair.create", idempotencyKey)
	repairID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		repair := domain.Repair{ID: s.ids.New(), CommunityID: in.CommunityID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.RepairDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateRepair(ctx, repair); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), CommunityID: in.CommunityID, ActorID: actorID, RepairID: repair.ID, Kind: "repair.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: in.CommunityID, Action: "repair.create", TargetType: "repair", TargetID: repair.ID, RequestID: meta.RequestID, CreatedAt: now})
		return repair.ID, nil
	})
	if err != nil {
		return domain.Repair{}, err
	}
	return s.repo.RepairByID(ctx, repairID)
}

func (s *RepairService) Transition(ctx context.Context, actorID, repairID string, to domain.RepairStatus, meta RequestMeta) (domain.Repair, error) {
	repair, err := s.repo.RepairByID(ctx, repairID)
	if err != nil {
		return domain.Repair{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Repair{}, err
	}
	member, _ := s.repo.Membership(ctx, repair.CommunityID, actorID)
	if !domain.CanEditRepair(actor, repair, &member) || !repair.CanTransition(to) {
		return domain.Repair{}, domain.ErrForbidden
	}
	repair.Status = to
	repair.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateRepair(ctx, repair); err != nil {
		return domain.Repair{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), CommunityID: repair.CommunityID, ActorID: actorID, RepairID: repair.ID, Kind: "repair." + string(to), CreatedAt: repair.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: repair.CommunityID, Action: "repair.transition", TargetType: "repair", TargetID: repair.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: repair.UpdatedAt})
	return repair, nil
}
