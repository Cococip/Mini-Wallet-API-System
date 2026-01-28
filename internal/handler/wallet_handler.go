package handler
import (
	"mini-wallet-api/internal/service"
	"net/http"
	"strconv"
	"github.com/labstack/echo/v4"
)
type WalletHandler struct {
	service service.WalletService
}
func NewWalletHandler(s service.WalletService) *WalletHandler {
	return &WalletHandler{service: s}
}
type TopUpRequest struct {
	UserID uint  `json:"user_id" validate:"required"`
	Amount int64 `json:"amount" validate:"required,gt=0"`
}
type TransferRequest struct {
	FromUserID uint  `json:"from_user_id" validate:"required"`
	ToUserID   uint  `json:"to_user_id" validate:"required"`
	Amount     int64 `json:"amount" validate:"required,gt=0"`
}
func (h *WalletHandler) TopUp(c echo.Context) error {
	req := new(TopUpRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	if err := h.service.TopUp(req.UserID, req.Amount); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "Top-up successful"})
}
func (h *WalletHandler) Transfer(c echo.Context) error {
	req := new(TransferRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	if err := h.service.Transfer(req.FromUserID, req.ToUserID, req.Amount); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "Transfer successful"})
}
func (h *WalletHandler) History(c echo.Context) error {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid user ID"})
	}
	history, err := h.service.GetHistory(uint(userID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"data": history})
}
