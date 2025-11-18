package service

import (
	"context"
	"golang-test-task/internal/errs"
	"golang-test-task/internal/ports"
)

type Service struct {
	numStorage ports.NumStorage
}

func New(numStorage ports.NumStorage) *Service {
	return &Service{
		numStorage: numStorage,
	}
}

func (s *Service) SaveNum(ctx context.Context, num int) ([]int, error) {
	err := s.numStorage.SaveNum(ctx, num)
	if err != nil {
		return nil, errs.WithOp(err, "saving num")
	}

	nums, err := s.numStorage.GetNums(ctx)
	if err != nil {
		return nil, errs.WithOp(err, "get nums")
	}

	return nums, nil
}
