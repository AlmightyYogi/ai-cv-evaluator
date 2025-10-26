package models

type Job struct {
	ID			string		`json:"id"`
	Status		string		`json:"status"`
	JobTitle	string		`json:"-"`
	CVID		string		`json:"-"`
	ReportID	string		`json:"-"`
	Result		*Evaluation	`json:"result,omitempty"`
}