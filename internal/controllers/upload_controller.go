package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"ai-cv-evaluator/internal/helpers"
	"ai-cv-evaluator/internal/models"
	"ai-cv-evaluator/internal/repositories"
	"github.com/google/uuid"
)

type UploadController struct {
	repo *repositories.PostgresRepo
}

func NewUploadController(repo *repositories.PostgresRepo) *UploadController {
	return &UploadController{repo: repo}
}

func (ctrl *UploadController) Upload(c *gin.Context) {
	cvFile, err := c.FormFile("cv")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CV file required"})
		return
	}
	reportFile, err := c.FormFile("report")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Report file required"})
		return
	}

	if !helpers.IsPDF(cvFile.Filename) || !helpers.IsPDF(reportFile.Filename) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Files must be PDF"})
		return
	}

	os.MkdirAll("./uploads", os.ModePerm)

	cvPath := filepath.Join("uploads", uuid.New().String()+"_"+cvFile.Filename)
	reportPath := filepath.Join("uploads", uuid.New().String()+"_"+reportFile.Filename)

	if err := c.SaveUploadedFile(cvFile, cvPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed saving CV: %v", err)})
		return
	}
	if err := c.SaveUploadedFile(reportFile, reportPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed saving report: %v", err)})
		return
	}

	cvDoc := &models.Document{ID: uuid.New().String(), Path: cvPath, Type: "cv"}
	reportDoc := &models.Document{ID: uuid.New().String(), Path: reportPath, Type: "report"}

	if err := ctrl.repo.SaveDocument(cvDoc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed saving CV doc to DB"})
		return
	}
	if err := ctrl.repo.SaveDocument(reportDoc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed saving report doc to DB"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"cv_id":     cvDoc.ID,
		"report_id": reportDoc.ID,
	})
}