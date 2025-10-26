package models

type Evaluation struct {
	CVMatchRate			float64	`json:"cv_match_rate"`
	CVFeedback			string	`json:"cv_feedback"`
	ProjectScore		float64	`json:"project_score"`
	ProjectFeedback		string	`json:"project_feedback"`
	OverallSummary		string	`json:"overall_summary"`
}