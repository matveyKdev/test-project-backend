package delivery

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	sharedomain "test-project/internal/shared/domain"
	sharedmiddleware "test-project/internal/shared/middleware"
	userdomain "test-project/internal/modules/user/domain"
	userusecase "test-project/internal/modules/user/usecase"
)

type Handler struct {
	authService *userusecase.AuthService
	service     *userusecase.Service
}

type authRequest struct {
	InitData string `json:"initData"`
}

type authResponse struct {
	Token string       `json:"token"`
	User  userResponse `json:"user"`
}

type userResponse struct {
	ID      int64 `json:"id"`
	Balance int64 `json:"balance"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(authService *userusecase.AuthService, service *userusecase.Service) *Handler {
	return &Handler{authService: authService, service: service}
}

func (h *Handler) AuthTelegram(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.InitData == "" {
		writeError(c, http.StatusBadRequest, "initData is required")
		return
	}

	result, err := h.authService.Authenticate(c.Request.Context(), req.InitData)
	if err != nil {
		switch {
		case errors.Is(err, userusecase.ErrInvalidInitData), errors.Is(err, userusecase.ErrInitDataExpired):
			writeError(c, http.StatusUnauthorized, "invalid init data")
		default:
			writeError(c, http.StatusInternalServerError, "internal error")
		}
		return
	}

	c.JSON(http.StatusOK, authResponse{
		Token: result.Token,
		User:  toUserResponse(result.User),
	})
}

func (h *Handler) GetMe(c *gin.Context) {
	userID, ok := sharedmiddleware.UserIDFromContext(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "missing auth")
		return
	}

	user, err := h.service.GetUser(c.Request.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, sharedomain.ErrNotFound):
			writeError(c, http.StatusNotFound, "user not found")
		default:
			writeError(c, http.StatusInternalServerError, "internal error")
		}
		return
	}

	c.JSON(http.StatusOK, toUserResponse(user))
}

func (h *Handler) ListLedger(c *gin.Context) {
	userID, ok := sharedmiddleware.UserIDFromContext(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "missing auth")
		return
	}

	limit := 20
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeError(c, http.StatusBadRequest, "invalid limit")
			return
		}
		if parsed > 100 {
			parsed = 100
		}
		limit = parsed
	}

	entries, err := h.service.ListLedger(c.Request.Context(), userID, limit)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal error")
		return
	}

	c.JSON(http.StatusOK, entries)
}

func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler) {
	router.POST("/auth/telegram", handler.AuthTelegram)
}

func RegisterProtectedRoutes(router *gin.RouterGroup, handler *Handler) {
	router.GET("/me", handler.GetMe)
	router.GET("/ledger", handler.ListLedger)
}

func toUserResponse(user userdomain.User) userResponse {
	return userResponse{
		ID:      user.ID,
		Balance: user.Balance,
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, errorResponse{Error: message})
}