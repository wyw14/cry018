package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry018/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, communityID string, filter SearchFilter) ([]domain.Repair, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, communityID, actorID)
	repairs, err := s.repo.ListRepairs(ctx, communityID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Repair, 0, len(repairs))
	for _, repair := range repairs {
		if !domain.CanViewRepair(actor, repair, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(repair.Title+" "+repair.Body), query) {
			continue
		}
		if filter.AuthorID != "" && repair.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && repair.Status != filter.Status {
			continue
		}
		if filter.From != nil && repair.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && repair.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(repair.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, repair)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Repair{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, communityID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, communityID, actorID)
	items, err := s.repo.ListActivities(ctx, communityID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.RepairID == "" {
			visible = append(visible, item)
			continue
		}
		repair, err := s.repo.RepairByID(ctx, item.RepairID)
		if err == nil && domain.CanViewRepair(actor, repair, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) CommunityStats(ctx context.Context, actorID, communityID string, now time.Time) (domain.Stats, error) {
	repairs, err := s.Search(ctx, actorID, communityID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleRepairs: len(repairs)}
	for _, repair := range repairs {
		if repair.Status == domain.RepairPublished {
			stats.Published++
		}
		if repair.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[repair.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, repair.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
