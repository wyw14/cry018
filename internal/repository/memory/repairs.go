package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry018/internal/domain"
)

func (s *Store) CreateRepair(ctx context.Context, repair domain.Repair) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.repairs[repair.ID]; exists {
		return domain.ErrConflict
	}
	s.repairs[repair.ID] = cloneRepair(repair)
	return nil
}

func (s *Store) UpdateRepair(ctx context.Context, repair domain.Repair) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.repairs[repair.ID]; !exists {
		return domain.ErrNotFound
	}
	s.repairs[repair.ID] = cloneRepair(repair)
	return nil
}

func (s *Store) RepairByID(ctx context.Context, id string) (domain.Repair, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Repair{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	repair, ok := s.repairs[id]
	if !ok {
		return domain.Repair{}, domain.ErrNotFound
	}
	return cloneRepair(repair), nil
}

func (s *Store) ListRepairs(ctx context.Context, communityID string) ([]domain.Repair, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Repair, 0, len(s.repairs))
	for _, repair := range s.repairs {
		if repair.CommunityID == communityID && repair.DeletedAt == nil {
			items = append(items, cloneRepair(repair))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.repairs[comment.RepairID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.RepairID] = append(s.comments[comment.RepairID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, repairID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[repairID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.CommunityID] = append(s.activities[activity.CommunityID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, communityID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[communityID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
