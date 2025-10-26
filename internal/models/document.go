package models

type Document struct {
	ID		string	`json:"id"`
	Type	string	`json:"type"`
	Path	string	`json:"-"`
}