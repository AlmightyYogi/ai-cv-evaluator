package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"ai-cv-evaluator/internal/models"
	"ai-cv-evaluator/internal/repositories"
	"ai-cv-evaluator/internal/services"
	"github.com/google/uuid"
)

type EvaluationController struct {
	service *services.EvaluationService
	repo    *repositories.PostgresRepo
}

func NewEvaluationController(service *services.EvaluationService, repo *repositories.PostgresRepo) *EvaluationController {
	return &EvaluationController{service: service, repo: repo}
}

type EvaluateRequest struct {
	JobTitle string `json:"job_title" binding:"required"`
	CVID     string `json:"cv_id" binding:"required"`
	ReportID string `json:"report_id" binding:"required"`
}

func (ctrl *EvaluationController) Evaluate(c *gin.Context) {
	var req EvaluateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cvDoc, err := ctrl.repo.GetDocument(req.CVID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "CV not found"})
		return
	}
	reportDoc, err := ctrl.repo.GetDocument(req.ReportID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Report not found"})
		return
	}

	job := &models.Job{
		ID:       uuid.New().String(),
		Status:   "queued",
		JobTitle: req.JobTitle,
		CVID:     cvDoc.ID,
		ReportID: reportDoc.ID,
	}
	ctrl.repo.SaveJob(job)

	go ctrl.service.ProcessEvaluation(job)

	c.JSON(http.StatusOK, gin.H{"id": job.ID, "status": job.Status})
}

func (ctrl *EvaluationController) GetResult(c *gin.Context) {
	id := c.Param("id")
	job, err := ctrl.repo.GetJob(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
	if job.Status == "completed" {
		c.JSON(http.StatusOK, job)
	} else {
		c.JSON(http.StatusOK, gin.H{"id": job.ID, "status": job.Status})
	}
}