package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry018/internal/domain"
)

type CommunityService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCommunityService(repo Repository, clock Clock, ids IDGenerator) *CommunityService {
	return &CommunityService{repo: repo, clock: clock, ids: ids}
}

func (s *CommunityService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Community, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Community{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Community{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateCommunity(ctx, ws); err != nil {
		return domain.Community{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{CommunityID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Community{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: ws.ID, Action: "community.create", TargetType: "community", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *CommunityService) Invite(ctx context.Context, actorID, communityID, email string, role domain.CommunityRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, communityID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageCommunity(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), CommunityID: communityID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: communityID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *CommunityService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{CommunityID: invite.CommunityID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *CommunityService) TransferOwnership(ctx context.Context, actorID, communityID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, communityID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, communityID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	community, err := s.repo.CommunityByID(ctx, communityID)
	if err != nil {
		return err
	}
	community.OwnerID = targetID
	community.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateCommunity(ctx, community); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CommunityID: communityID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
