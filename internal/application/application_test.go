package application_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wyw14/cry018/internal/application"
	"github.com/wyw14/cry018/internal/domain"
	"github.com/wyw14/cry018/internal/repository/memory"
	"github.com/wyw14/cry018/internal/service"
)

var testNow = time.Date(2026, 8, 16, 3, 0, 0, 0, time.UTC)

func seedIdentity(t *testing.T, repo *memory.Store, id, email string, role domain.PlatformRole) domain.User {
	t.Helper()
	user := domain.User{ID: id, Email: email, PasswordHash: "hash", DisplayName: id, Role: role, Status: domain.UserActive, CreatedAt: testNow, UpdatedAt: testNow}
	if err := repo.CreateUser(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	return user
}

func seedCommunity(t *testing.T, repo *memory.Store, id string, owner domain.User, members ...domain.User) domain.Community {
	t.Helper()
	ws := domain.Community{ID: id, Name: "studio", OwnerID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow}
	if err := repo.CreateCommunity(context.Background(), ws); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertMembership(context.Background(), domain.Membership{CommunityID: id, UserID: owner.ID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: testNow}); err != nil {
		t.Fatal(err)
	}
	for _, user := range members {
		if err := repo.UpsertMembership(context.Background(), domain.Membership{CommunityID: id, UserID: user.ID, Role: domain.RoleMember, Status: domain.MembershipActive, JoinedAt: testNow}); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

func TestCommunityViewsRespectRepairVisibility(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	member := seedIdentity(t, repo, "member", "member@example.test", domain.PlatformUser)
	ws := seedCommunity(t, repo, "community", owner, member)
	repairs := []domain.Repair{
		{ID: "public", CommunityID: ws.ID, Title: "published public", Visibility: domain.VisibilityPublic, Status: domain.RepairPublished, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
		{ID: "community", CommunityID: ws.ID, Title: "team design", Visibility: domain.VisibilityCommunity, Status: domain.RepairPublished, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
		{ID: "private", CommunityID: ws.ID, Title: "secret boss", Visibility: domain.VisibilityPrivate, Status: domain.RepairDraft, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
	}
	for _, repair := range repairs {
		if err := repo.CreateRepair(context.Background(), repair); err != nil {
			t.Fatal(err)
		}
		if err := repo.AppendActivity(context.Background(), domain.Activity{ID: "a-" + repair.ID, CommunityID: ws.ID, ActorID: owner.ID, RepairID: repair.ID, Kind: "repair.updated", CreatedAt: testNow}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.CreateComment(context.Background(), domain.Comment{ID: "c-private", RepairID: "private", AuthorID: owner.ID, Body: "hidden", CreatedAt: testNow}); err != nil {
		t.Fatal(err)
	}

	discovery := application.NewDiscoveryService(repo)
	items, err := discovery.Search(context.Background(), member.ID, ws.ID, application.SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("search leaked or hid repairs: got %d, want 2", len(items))
	}
	for _, repair := range items {
		if repair.ID == "private" {
			t.Fatal("private repair leaked through search")
		}
	}
	activity, err := discovery.RecentActivity(context.Background(), member.ID, ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(activity) != 2 {
		t.Fatalf("activity leaked private repair: got %d, want 2", len(activity))
	}
	stats, err := discovery.CommunityStats(context.Background(), member.ID, ws.ID, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if stats.VisibleRepairs != 2 || stats.Comments != 0 {
		t.Fatalf("stats leaked private data: %+v", stats)
	}
}

func TestRefreshOnlyOneConcurrentRotationSucceeds(t *testing.T) {
	repo := memory.New()
	clock := service.FixedClock{Time: testNow}
	tokenManager := service.JWTManager{Secret: []byte("0123456789abcdef0123456789abcdef"), AccessTTL: 15 * time.Minute, Clock: clock.Now}
	hasher := service.BcryptHasher{Cost: 4}
	auth := application.NewAuthService(repo, clock, service.UUIDGenerator{}, hasher, tokenManager, 24*time.Hour)
	if _, err := auth.Register(context.Background(), "player@example.test", "a-secure-password", "Player"); err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.Login(context.Background(), "player@example.test", "a-secure-password")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 24
	start := make(chan struct{})
	var successes atomic.Int32
	var replays atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := auth.Refresh(context.Background(), tokens.RefreshToken)
			switch {
			case err == nil:
				successes.Add(1)
			case errors.Is(err, domain.ErrTokenReplayed):
				replays.Add(1)
			case errors.Is(err, domain.ErrTokenRevoked), errors.Is(err, domain.ErrNotFound):
				replays.Add(1)
			default:
				t.Errorf("unexpected refresh error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("refresh token rotated %d times, want exactly 1", got)
	}
	if got := replays.Load(); got != workers-1 {
		t.Fatalf("replay count %d, want %d", got, workers-1)
	}
}

func TestRepeatedCreateReturnsSingleRepair(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	ws := seedCommunity(t, repo, "community", owner)
	serviceUnderTest := application.NewRepairService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})

	const workers = 20
	start := make(chan struct{})
	ids := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			repair, err := serviceUnderTest.Create(context.Background(), owner.ID, "client-request-77", application.CreateRepairInput{CommunityID: ws.ID, Title: "Shared mechanic", Type: "mechanic", Visibility: domain.VisibilityCommunity}, application.RequestMeta{RequestID: "request"})
			if err != nil {
				t.Errorf("create repair: %v", err)
				return
			}
			ids <- repair.ID
		}()
	}
	close(start)
	wg.Wait()
	close(ids)
	var first string
	for id := range ids {
		if first == "" {
			first = id
		}
		if id != first {
			t.Fatalf("idempotent requests returned different IDs: %s and %s", first, id)
		}
	}
	repairs, err := repo.ListRepairs(context.Background(), ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(repairs) != 1 {
		t.Fatalf("created %d repairs, want 1", len(repairs))
	}
}

func TestCanceledInviteLeavesNoSideEffects(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	ws := seedCommunity(t, repo, "community", owner)
	repo.SetDelay(200 * time.Millisecond)
	communityService := application.NewCommunityService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := communityService.Invite(ctx, owner.ID, ws.ID, "new@example.test", domain.RoleMember, application.RequestMeta{RequestID: "cancelled"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("invite error = %v, want deadline exceeded", err)
	}
	invites, err := repo.ListInvitations(context.Background(), ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(invites) != 0 {
		t.Fatalf("cancelled request created %d invitations", len(invites))
	}
	audits, err := repo.ListAudits(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("cancelled request wrote %d audit events", len(audits))
	}
}

func TestOwnershipTransferFailureKeepsOriginalOwner(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	target := seedIdentity(t, repo, "target", "target@example.test", domain.PlatformUser)
	ws := seedCommunity(t, repo, "community", owner, target)
	repo.SetOwnershipFailure(true)
	communityService := application.NewCommunityService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})
	err := communityService.TransferOwnership(context.Background(), owner.ID, ws.ID, target.ID, application.RequestMeta{RequestID: "transfer"})
	if err == nil {
		t.Fatal("expected simulated transfer failure")
	}
	after, _ := repo.CommunityByID(context.Background(), ws.ID)
	oldMembership, _ := repo.Membership(context.Background(), ws.ID, owner.ID)
	newMembership, _ := repo.Membership(context.Background(), ws.ID, target.ID)
	if after.OwnerID != owner.ID || oldMembership.Role != domain.RoleOwner || newMembership.Role != domain.RoleMember {
		t.Fatalf("failed transfer changed state: community=%+v old=%+v target=%+v", after, oldMembership, newMembership)
	}
}
