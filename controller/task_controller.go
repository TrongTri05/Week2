package controller

import (
	"BT_Week2/models"
	"net/http"
	"strconv"
	"time"

	"BT_Week2/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TaskController struct {
	taskRepo  repository.TaskRepo
	auditRepo repository.AuditRepo
}

func NewTaskController(
	taskRepo repository.TaskRepo,
	auditRepo repository.AuditRepo,
) *TaskController {
	return &TaskController{
		taskRepo:  taskRepo,
		auditRepo: auditRepo,
	}
}

func (ctr *TaskController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit
	ownerQuery := c.Query("owner")
	var owner *uuid.UUID
	if ownerQuery != "" {
		if u, err := uuid.Parse(ownerQuery); err == nil {
			owner = &u
		}
	}
	arr, err := ctr.taskRepo.List(offset, limit, owner)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"page": page, "limit": limit, "data": arr})
}

func (ctr *TaskController) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	t, err := ctr.taskRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (ctr *TaskController) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	t, err := ctr.taskRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	uidStr := c.GetString("user_id")
	role := c.GetString("role")
	uid, err := uuid.Parse(uidStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if role != "admin" && t.OwnerID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "not allowed"})
		return
	}
	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Completed   *bool   `json:"completed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Description != nil {
		t.Description = *req.Description
	}
	if req.Completed != nil {
		t.Completed = *req.Completed
	}
	t.UpdatedAt = time.Now()
	if err := ctr.taskRepo.Update(t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = ctr.auditRepo.Create(&models.AuditLog{ID: uuid.New(), UserID: uid, Action: "update", Resource: "task", Timestamp: time.Now(), Meta: "task_id=" + t.ID.String()})
	c.JSON(http.StatusOK, t)
}

func (ctr *TaskController) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	t, err := ctr.taskRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	uidStr := c.GetString("user_id")
	role := c.GetString("role")
	uid, err := uuid.Parse(uidStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if role != "admin" && t.OwnerID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "not allowed"})
		return
	}
	if err := ctr.taskRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = ctr.auditRepo.Create(&models.AuditLog{ID: uuid.New(), UserID: uid, Action: "delete", Resource: "task", Timestamp: time.Now(), Meta: "task_id=" + id.String()})
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (ctr *TaskController) Create(c *gin.Context) {
	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uidStr := c.GetString("user_id")
	uid, err := uuid.Parse(uidStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	t := &models.Task{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		OwnerID:     uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := ctr.taskRepo.Create(t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = ctr.auditRepo.Create(&models.AuditLog{
		ID:        uuid.New(),
		UserID:    uid,
		Action:    "create",
		Resource:  "task",
		Timestamp: time.Now(),
		Meta:      "task_id=" + t.ID.String(),
	})
	c.JSON(http.StatusCreated, t)
}
