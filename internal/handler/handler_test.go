package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type serviceMock struct {
	mock.Mock
}

func (m *serviceMock) SaveNum(ctx context.Context, num int) ([]int, error) {
	args := m.Called(ctx, num)
	var out []int
	if v := args.Get(0); v != nil {
		out = v.([]int)
	}
	return out, args.Error(1)
}

func TestHandler_SaveNum_Table(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(t *testing.T, e *echo.Echo) (*Handler, *http.Request, func())
		wantStatus int
		wantBody   []int
	}{
		{
			name: "success",
			setup: func(t *testing.T, e *echo.Echo) (*Handler, *http.Request, func()) {
				m := &serviceMock{}
				m.On("SaveNum", mock.Anything, 3).Return([]int{3}, nil).Once()

				data, err := json.Marshal(SaveNumReq{Num: 3})
				require.NoError(t, err)
				req := httptest.NewRequest(http.MethodPost, "/num", bytes.NewReader(data))
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				h := NewHandler(m)
				return h, req, func() {
					m.AssertCalled(t, "SaveNum", mock.Anything, 3)
					m.AssertExpectations(t)
				}
			},
			wantStatus: http.StatusOK,
			wantBody:   []int{3},
		},
		{
			name: "bad request (invalid json)",
			setup: func(t *testing.T, e *echo.Echo) (*Handler, *http.Request, func()) {
				m := &serviceMock{}
				req := httptest.NewRequest(http.MethodPost, "/num", bytes.NewReader([]byte("not-json")))
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				h := NewHandler(m)
				return h, req, func() {
					m.AssertNotCalled(t, "SaveNum", mock.Anything, mock.Anything)
					m.AssertExpectations(t)
				}
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   nil,
		},
		{
			name: "service error -> 500",
			setup: func(t *testing.T, e *echo.Echo) (*Handler, *http.Request, func()) {
				m := &serviceMock{}
				m.On("SaveNum", mock.Anything, 5).Return(([]int)(nil), errors.New("boom")).Once()

				data, err := json.Marshal(SaveNumReq{Num: 5})
				require.NoError(t, err)
				req := httptest.NewRequest(http.MethodPost, "/num", bytes.NewReader(data))
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				h := NewHandler(m)
				return h, req, func() {
					m.AssertCalled(t, "SaveNum", mock.Anything, 5)
					m.AssertExpectations(t)
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantBody:   nil,
		},
	}

	for _, tt := range tests {
		e := echo.New()
		t.Run(tt.name, func(t *testing.T) {
			h, req, after := tt.setup(t, e)

			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.SaveNum(c)
			require.NoError(t, err)
			require.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusOK {
				var resp []int
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
				require.Equal(t, tt.wantBody, resp)
			} else {
				require.Equal(t, 0, rec.Body.Len())
			}

			if after != nil {
				after()
			}
		})
	}
}
