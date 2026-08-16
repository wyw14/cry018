package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry018/internal/domain"
)

type CollaborationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCollaborationService(repo Repository, clock Clock, ids IDGenerator) *CollaborationService {
	return &CollaborationService{repo: repo, clock: clock, ids: ids}
}

func (s *CollaborationService) Comment(ctx context.Context, actorID, repairID, body string, mentions []string, meta RequestMeta) (domain.Comment, error) {
	repair, err := s.repo.RepairByID(ctx, repairID)
	if err != nil {
		return domain.Comment{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Comment{}, err
	}
	member, _ := s.repo.Membership(ctx, repair.CommunityID, actorID)
	if !domain.CanViewRepair(actor, repair, &member) || strings.TrimSpace(body) == "" {
		return domain.Comment{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: s.ids.New(), RepairID: repairID, AuthorID: actorID, Body: strings.TrimSpace(body), Mentions: append([]string(nil), mentions...), CreatedAt: now}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return domain.Comment{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), CommunityID: repair.CommunityID, ActorID: actorID, RepairID: repair.ID, Kind: "comment.created", CreatedAt: now})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: repair.CommunityID, Action: "comment.create", TargetType: "comment", TargetID: comment.ID, RequestID: meta.RequestID, CreatedAt: now})
	return comment, nil
}

func (s *CollaborationService) Comments(ctx context.Context, actorID, repairID string) ([]domain.Comment, error) {
	repair, err := s.repo.RepairByID(ctx, repairID)
	if err != nil {
		return nil, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, repair.CommunityID, actorID)
	if !domain.CanViewRepair(actor, repair, &member) {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListComments(ctx, repairID)
}
