package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"ai-cv-evaluator/internal/models"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
	db   *sql.DB
}

func NewPostgresRepo(url string) (*PostgresRepo, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}

	_, err = pool.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			path TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS jobs (
			id TEXT PRIMARY KEY,
			status TEXT NOT NULL,
			job_title TEXT NOT NULL,
			cv_id TEXT NOT NULL,
			report_id TEXT NOT NULL,
			result JSONB
		);
	`)
	if err != nil {
		return nil, err
	}

	db := stdlib.OpenDBFromPool(pool)

	return &PostgresRepo{pool: pool, db: db}, nil
}

func (r *PostgresRepo) Close() {
	r.pool.Close()
}

func (r *PostgresRepo) SaveDocument(doc *models.Document) error {
	doc.ID = uuid.New().String()
	_, err := r.pool.Exec(context.Background(),
		`INSERT INTO documents (id, type, path) VALUES ($1, $2, $3)`,
		doc.ID, doc.Type, doc.Path,
	)
	return err
}

func (r *PostgresRepo) GetDocument(id string) (*models.Document, error) {
	doc := &models.Document{}
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, type, path FROM documents WHERE id = $1`,
		id,
	).Scan(&doc.ID, &doc.Type, &doc.Path)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (r *PostgresRepo) SaveJob(job *models.Job) error {
	job.ID = uuid.New().String()
	_, err := r.pool.Exec(context.Background(),
		`INSERT INTO jobs (id, status, job_title, cv_id, report_id, result)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		job.ID, job.Status, job.JobTitle, job.CVID, job.ReportID, job.Result,
	)
	return err
}

func (r *PostgresRepo) GetJob(id string) (*models.Job, error) {
	job := &models.Job{}
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, status, job_title, cv_id, report_id, result
		 FROM jobs WHERE id = $1`,
		id,
	).Scan(&job.ID, &job.Status, &job.JobTitle, &job.CVID, &job.ReportID, &job.Result)
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (r *PostgresRepo) UpdateJob(job *models.Job) error {
	query := `
		UPDATE jobs
		SET status = $1,
			result = $2
		WHERE id = $3
	`

	var resultJSON []byte
	if job.Result != nil {
		var err error
		resultJSON, err = json.Marshal(job.Result)
		if err != nil {
			return fmt.Errorf("failed to serialize result: %w", err)
		}
	}

	_, err := r.db.Exec(query, job.Status, resultJSON, job.ID)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	return nil
}