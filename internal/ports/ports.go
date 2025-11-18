package ports

import "context"

type NumStorage interface {
	SaveNum(ctx context.Context, num int) error
	GetNums(ctx context.Context) ([]int, error)
}
