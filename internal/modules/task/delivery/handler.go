package delivery

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	sharedomain "test-project/internal/shared/domain"
	sharedmiddleware "test-project/internal/shared/middleware"
	taskusecase "test-project/internal/modules/task/usecase"
)

type Handler struct {
	service *taskusecase.Service
}

type taskResponse struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int64  `json:"points"`
}

type completionResponse struct {
	TaskID  int64 `json:"taskId"`
	Points  int64 `json:"points"`
	Balance int64 `json:"balance"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(service *taskusecase.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListTasks(c *gin.Context) {
	tasks, err := h.service.ListTasks(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal error")
		return
	}

	response := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		response = append(response, taskResponse{
			ID:          t.ID,
			Title:       t.Title,
			Description: t.Description,
			Points:      t.Points,
		})
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) CompleteTask(c *gin.Context) {
	userID, ok := sharedmiddleware.UserIDFromContext(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "missing auth")
		return
	}

	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || taskID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid task id")
		return
	}

	result, err := h.service.CompleteTask(c.Request.Context(), userID, taskID)
	if err != nil {
		switch {
		case errors.Is(err, sharedomain.ErrAlreadyCompleted):
			writeError(c, http.StatusConflict, "task already completed")
		case errors.Is(err, sharedomain.ErrNotFound):
			writeError(c, http.StatusNotFound, "task not found")
		case errors.Is(err, taskusecase.ErrTaskInactive):
			writeError(c, http.StatusConflict, "task inactive")
		default:
			writeError(c, http.StatusInternalServerError, "internal error")
		}
		return
	}

	c.JSON(http.StatusOK, completionResponse{
		TaskID:  result.TaskID,
		Points:  result.Points,
		Balance: result.Balance,
	})
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	router.GET("/tasks", handler.ListTasks)
	router.POST("/tasks/:id/complete", handler.CompleteTask)
}

func writeError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, errorResponse{Error: message})
}
