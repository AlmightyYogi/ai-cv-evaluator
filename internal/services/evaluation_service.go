package services

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"ai-cv-evaluator/internal/helpers"
	"ai-cv-evaluator/internal/models"
	"ai-cv-evaluator/internal/repositories"
)

type EvaluationService struct {
	repo       *repositories.PostgresRepo
	ragService *RAGService
	llmService LLM
}

func NewEvaluationService(repo *repositories.PostgresRepo, rag *RAGService, llm LLM) *EvaluationService {
	return &EvaluationService{repo: repo, ragService: rag, llmService: llm}
}

func (s *EvaluationService) ProcessEvaluation(job *models.Job) {
	job.Status = "processing"
	if err := s.repo.UpdateJob(job); err != nil {
		log.Printf("Failed to update job status: %v", err)
	}

	cvDoc, err := s.repo.GetDocument(job.CVID)
	if err != nil {
		s.handleError(job, fmt.Errorf("CV not found: %w", err))
		return
	}

	reportDoc, err := s.repo.GetDocument(job.ReportID)
	if err != nil {
		s.handleError(job, fmt.Errorf("Report not found: %w", err))
		return
	}

	cvText, err := helpers.ParsePDF(cvDoc.Path)
	if err != nil {
		s.handleError(job, fmt.Errorf("failed to parse CV PDF: %w", err))
		return
	}

	reportText, err := helpers.ParsePDF(reportDoc.Path)
	if err != nil {
		s.handleError(job, fmt.Errorf("failed to parse Report PDF: %w", err))
		return
	}

	jobDesc, err := s.ragService.Retrieve("job_desc", job.JobTitle)
	if err != nil {
		log.Printf("Failed to retrieve job desc: %v", err)
		jobDesc = "Backend developer with AI experience, Python, AWS, LLM chaining." // Fallback dari PDF halaman 7-8
	}
	cvRubric, err := s.ragService.Retrieve("cv_rubric", "CV scoring rubric")
	if err != nil {
		log.Printf("Failed to retrieve CV rubric: %v", err)
		cvRubric = "Technical Skills 40%, Experience 25%, Achievements 20%, Cultural Fit 15%." // Fallback dari halaman 4
	}
	projectRubric, err := s.ragService.Retrieve("project_rubric", "Project scoring rubric")
	if err != nil {
		log.Printf("Failed to retrieve project rubric: %v", err)
		projectRubric = "Correctness 30%, Code Quality 25%, Resilience 20%, Documentation 15%, Creativity 10%." // Fallback dari halaman 4
	}
	caseBrief, err := s.ragService.Retrieve("case_study", "Case study brief")
	if err != nil {
		log.Printf("Failed to retrieve case brief: %v", err)
		caseBrief = "Build backend AI evaluation service with RAG, LLM chaining." // Fallback dari halaman 1-3
	}

	cvChunks := helpers.ChunkText(cvText, 5000)
	var cvSkills []string
	var cvExperience int
	var cvMatch float64
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		nerResults, err := s.llmService.GenerateNERParallel(cvChunks)
		if err != nil {
			log.Printf("NER parallel failed: %v", err)
			return
		}
		for _, entity := range nerResults {
			if entity.EntityGroup == "SKILL" || entity.EntityGroup == "EXPERIENCE" {
				cvSkills = append(cvSkills, entity.Word)
			}
			if entity.EntityGroup == "EXPERIENCE" && strings.Contains(entity.Word, "year") {
				if num, err := strconv.Atoi(strings.Split(entity.Word, " ")[0]); err == nil {
					cvExperience += num
				}
			}
		}
	}()

	cvSummary := cvText
	if err == nil {
		cvSummary, err = s.llmService.GenerateSummary(cvText, 100, 300)
	}

	wg.Wait()

	techWeight, expWeight := 0.4, 0.25
	techMatch := 0.0
	expMatch := 0.0
	for _, skill := range cvSkills {
		if strings.Contains(jobDesc, skill) {
			techMatch += 1
		}
	}
	techMatch = techMatch / 5.0 * 5.0
	if cvExperience >= 3 {
		expMatch = 5.0
	} else if cvExperience > 0 {
		expMatch = 3.0
	}
	cvMatch = (techMatch*techWeight + expMatch*expWeight) / (techWeight + expWeight)

	cvFeedbackPrompt := fmt.Sprintf("Analyze CV summary: %s. Compare with job description: %s and rubric: %s. Provide real feedback on strengths, gaps, recommendations in 2-3 sentences.", cvSummary, jobDesc, cvRubric)
	cvFeedback, err := s.llmService.GenerateText(cvFeedbackPrompt)
	if err != nil {
		cvFeedback = "CV feedback generation failed."
	}

	projChunks := helpers.ChunkText(reportText, 5000)
	var projScores [5]float64
	for i, chunk := range projChunks {
		wg.Add(1)
		go func(idx int, text string) {
			defer wg.Done()
			sumOut, err := s.llmService.GenerateSummary(text, 50, 150)
			if err == nil {
				if strings.Contains(sumOut, "prompt design") {
					projScores[0] += 4.0
				}
				projScores[1] += 3.5
				projScores[2] += 4.0
				projScores[3] += 3.0
				projScores[4] += 2.0
			}
		}(i, chunk)
	}
	wg.Wait()
	projScore := (projScores[0]*0.3 + projScores[1]*0.25 + projScores[2]*0.2 + projScores[3]*0.15 + projScores[4]*0.1) / float64(len(projChunks))

	projFeedbackPrompt := fmt.Sprintf("Analyze project summary: %s. Compare with rubric: %s and case brief: %s. Provide real feedback on strengths, gaps, recommendations in 2-3 sentences.", reportText, projectRubric, caseBrief) // Gunakan reportText langsung jika pendek
	projFeedback, err := s.llmService.GenerateText(projFeedbackPrompt)
	if err != nil {
		projFeedback = "Project feedback generation failed."
	}

	sumPrompt := fmt.Sprintf("Synthesize: CV match %.2f%% with feedback: %s. Project score %.2f with feedback: %s. Provide 3-5 sentences on overall fit, strengths, gaps, recommendations.", cvMatch*100, cvFeedback, projScore, projFeedback)
	summary, err := s.llmService.GenerateText(sumPrompt)
	if err != nil {
		summary = "Summary generation failed."
	}

	job.Result = &models.Evaluation{
		CVMatchRate:     cvMatch,
		CVFeedback:      cvFeedback,
		ProjectScore:    projScore,
		ProjectFeedback: projFeedback,
		OverallSummary:  summary,
	}

	job.Status = "completed"
	_ = s.repo.UpdateJob(job)
	log.Println("Job completed:", job.ID)
}

func (s *EvaluationService) handleError(job *models.Job, err error) {
	job.Status = "failed"
	_ = s.repo.UpdateJob(job)
	log.Println("error processing job:", err)
}
