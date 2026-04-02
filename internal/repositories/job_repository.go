package repositories

import "database/sql"

type JobRepository struct {
	DB *sql.DB
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{DB: db}
}

func (r *JobRepository) Create(jobID string, total int) error {
	_, err := r.DB.Exec(`
		INSERT INTO jobs (id, status, total, processed)
		VALUES ($1, 'QUEUED', $2, 0)
	`, jobID, total)

	return err
}

func (r *JobRepository) UpdateStatus(jobID string, status string) {
	r.DB.Exec(`UPDATE jobs SET status=$1, updated_at=NOW() WHERE id=$2`, status, jobID)
}

func (r *JobRepository) UpdateProgress(jobID string, processed int, total int) {
	progress := (processed * 100) / total

	r.DB.Exec(`
		UPDATE jobs 
		SET processed=$1, progress=$2, updated_at=NOW()
		WHERE id=$3
	`, processed, progress, jobID)
}

func (r *JobRepository) Complete(jobID, path string) {
	r.DB.Exec(`
		UPDATE jobs 
		SET status='DONE', result_path=$1, progress=100, updated_at=NOW()
		WHERE id=$2
	`, path, jobID)
}

func (r *JobRepository) Fail(jobID, errMsg string) {
	r.DB.Exec(`
		UPDATE jobs 
		SET status='FAILED', error=$1
		WHERE id=$2
	`, errMsg, jobID)
}

func (r *JobRepository) Cancel(jobID string) {
	r.DB.Exec(`UPDATE jobs SET status='CANCELLED' WHERE id=$1`, jobID)
}

func (r *JobRepository) Get(jobID string) (map[string]interface{}, error) {
	row := r.DB.QueryRow(`
		SELECT id, status, progress, processed, total, result_path
		FROM jobs WHERE id=$1
	`, jobID)

	var id, status, path sql.NullString
	var progress, processed, total int

	err := row.Scan(&id, &status, &progress, &processed, &total, &path)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"job_id":    id.String,
		"status":    status.String,
		"progress":  progress,
		"processed": processed,
		"total":     total,
		"file":      path.String,
	}, nil
}
