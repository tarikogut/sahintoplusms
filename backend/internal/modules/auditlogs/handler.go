package auditlogs

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	ListLogs(page, perPage int, userID uint, action, resource string) ([]models.AuditLog, int64, error)
	FindLogByID(id uint) (*models.AuditLog, error)
}

type Handler struct {
	repo *Repository
	db   *gorm.DB
}

func NewHandler(repo *Repository, db *gorm.DB) *Handler {
	return &Handler{repo: repo, db: db}
}

func (h *Handler) ListLogs(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	action := c.Query("action")
	resource := c.Query("resource")

	logs, total, err := h.repo.ListLogs(page, perPage, uint(userID), action, resource)
	if err != nil {
		response.InternalError(c, "failed to fetch audit logs")
		return
	}

	response.Paginated(c, logs, total, page, perPage)
}

func (h *Handler) GetLog(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid log ID")
		return
	}

	log, err := h.repo.FindLogByID(uint(id))
	if err != nil {
		response.NotFound(c, "audit log not found")
		return
	}

	response.Success(c, log)
}

func (h *Handler) GetMyLogs(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	logs, total, err := h.repo.ListLogs(page, perPage, accountID, "", "")
	if err != nil {
		response.InternalError(c, "failed to fetch audit logs")
		return
	}

	response.Paginated(c, logs, total, page, perPage)
}
