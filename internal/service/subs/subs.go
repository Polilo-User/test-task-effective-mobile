package subs

import (
	"context"

	"github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/model"
	"github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/store"
	"github.com/Polilo-User/test-task-effective-mobile/internal/utils"
)

type SubService struct {
	store *store.Store
}

func New(store *store.Store) *SubService {
	return &SubService{
		store: store,
	}
}

func (s *SubService) CreateSubscription(ctx context.Context, sub *model.Sub) (*model.Sub, error) {
	return s.store.CreateSubscription(ctx, sub)
}

func (s *SubService) GetSubscription(ctx context.Context, ID string) (*model.Sub, error) {
	return s.store.GetSubscription(ctx, ID)
}

func (s *SubService) DeleteSubscription(ctx context.Context, ID string) error {
	return s.store.DeleteSubscription(ctx, ID)
}

func (s *SubService) UpdateSubscription(ctx context.Context, ID string, sub *model.Sub) (newSub *model.Sub, err error) {
	return s.store.UpdateSubscription(ctx, ID, sub)
}

func (s *SubService) GetTotalCostByPeriod(ctx context.Context, req model.GetTotalCostRequest) (int64, error) {
	sdt, err := utils.ToTimestamp(req.StartDate)
	if err != nil {
		return 0, err
	}
	edt, err := utils.ToTimestamp(req.EndDate)
	if err != nil {
		return 0, err
	}

	filter := model.TotalCostFilter{
		StartDate: sdt,
		EndDate:   edt,
	}

	if req.UserID != nil && *req.UserID != "" {
		filter.UserID = req.UserID
	}

	if req.ServiceName != nil && *req.ServiceName != "" {
		filter.ServiceName = req.ServiceName
	}

	return s.store.GetTotalCostByPeriod(ctx, filter)
}
