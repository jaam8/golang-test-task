package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type numStorageMock struct {
	mock.Mock
}

func (m *numStorageMock) SaveNum(ctx context.Context, num int) error {
	args := m.Called(ctx, num)
	return args.Error(0)
}

func (m *numStorageMock) GetNums(ctx context.Context) ([]int, error) {
	args := m.Called(ctx)
	var out []int
	if v := args.Get(0); v != nil {
		out = v.([]int)
	}
	return out, args.Error(1)
}

func TestService_SaveNum_Table(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		setup           func(t *testing.T) (*Service, int, func())
		wantNums        []int
		wantErr         bool
		wantErrContains string
	}{
		{
			name: "success returns sorted nums",
			setup: func(t *testing.T) (*Service, int, func()) {
				m := &numStorageMock{}
				m.On("SaveNum", mock.Anything, 2).Return(nil).Once()
				m.On("GetNums", mock.Anything).Return([]int{1, 2, 3}, nil).Once()
				svc := New(m)
				return svc, 2, func() {
					m.AssertCalled(t, "SaveNum", mock.Anything, 2)
					m.AssertExpectations(t)
				}
			},
			wantNums: []int{1, 2, 3},
		},
		{
			name: "storage save error is wrapped",
			setup: func(t *testing.T) (*Service, int, func()) {
				m := &numStorageMock{}
				m.On("SaveNum", mock.Anything, 10).Return(errors.New("save fail")).Once()
				svc := New(m)
				return svc, 10, func() {
					m.AssertCalled(t, "SaveNum", mock.Anything, 10)
					m.AssertExpectations(t)
				}
			},
			wantErr:         true,
			wantErrContains: "saving num",
		},
		{
			name: "storage get error is wrapped",
			setup: func(t *testing.T) (*Service, int, func()) {
				m := &numStorageMock{}
				m.On("SaveNum", mock.Anything, 10).Return(nil).Once()
				m.On("GetNums", mock.Anything).Return(([]int)(nil), errors.New("get fail")).Once()
				svc := New(m)
				return svc, 10, func() {
					m.AssertCalled(t, "SaveNum", mock.Anything, 10)
					m.AssertExpectations(t)
				}
			},
			wantErr:         true,
			wantErrContains: "get nums",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc, input, after := tt.setup(t)
			ctx := context.Background()

			nums, err := svc.SaveNum(ctx, input)
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrContains != "" {
					require.Contains(t, err.Error(), tt.wantErrContains)
				}
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.wantNums, nums)

			if after != nil {
				after()
			}
		})
	}
}
