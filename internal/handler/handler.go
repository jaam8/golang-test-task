package handler

import (
	"context"
	"golang-test-task/internal/errs"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Service interface {
	SaveNum(ctx context.Context, num int) ([]int, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// SaveNum
// @Summary save num returns sorted nums
// @Description save num from request and returns all sorted nums in DB
// @Accept json
// @Produce json
// @Param request body SaveNumReq true "save number request"
// @Success 200 {array} int
// @Failure 400
// @Failure 500
// @Router /num [post]
func (h *Handler) SaveNum(c echo.Context) error {
	var req SaveNumReq
	if err := c.Bind(&req); err != nil {
		log.Println(errs.WithOp(err, "deserialize request"))
		return c.NoContent(http.StatusBadRequest)
	}

	nums, err := h.service.SaveNum(c.Request().Context(), req.Num)
	if err != nil {
		log.Println(errs.WithOp(err, "save num"))
		return c.NoContent(http.StatusInternalServerError)
	}

	return c.JSON(http.StatusOK, nums)
}
