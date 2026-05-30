package repository

import (
	"context"

	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
)

type ScholarRepository struct{}

func NewScholarRepository() *ScholarRepository {
	return &ScholarRepository{}
}

func (r *ScholarRepository) Create(ctx context.Context, scholar *models.Scholar) error {
	query := `
		INSERT INTO scholars (username, email, password_hash, real_name, institution, research_field, academic_title, biography)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING scholar_id, created_at, updated_at, is_active
	`

	err := DB.QueryRow(ctx, query,
		scholar.Username,
		scholar.Email,
		scholar.PasswordHash,
		scholar.RealName,
		scholar.Institution,
		scholar.ResearchField,
		scholar.AcademicTitle,
		scholar.Biography,
	).Scan(&scholar.ScholarID, &scholar.CreatedAt, &scholar.UpdatedAt, &scholar.IsActive)

	return err
}

func (r *ScholarRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Scholar, error) {
	query := `
		SELECT scholar_id, username, email, password_hash, real_name, institution, research_field, academic_title, biography, is_active, created_at, updated_at
		FROM scholars
		WHERE scholar_id = $1
	`

	var scholar models.Scholar
	err := DB.QueryRow(ctx, query, id).Scan(
		&scholar.ScholarID,
		&scholar.Username,
		&scholar.Email,
		&scholar.PasswordHash,
		&scholar.RealName,
		&scholar.Institution,
		&scholar.ResearchField,
		&scholar.AcademicTitle,
		&scholar.Biography,
		&scholar.IsActive,
		&scholar.CreatedAt,
		&scholar.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &scholar, nil
}

func (r *ScholarRepository) GetByEmail(ctx context.Context, email string) (*models.Scholar, error) {
	query := `
		SELECT scholar_id, username, email, password_hash, real_name, institution, research_field, academic_title, biography, is_active, created_at, updated_at
		FROM scholars
		WHERE email = $1
	`

	var scholar models.Scholar
	err := DB.QueryRow(ctx, query, email).Scan(
		&scholar.ScholarID,
		&scholar.Username,
		&scholar.Email,
		&scholar.PasswordHash,
		&scholar.RealName,
		&scholar.Institution,
		&scholar.ResearchField,
		&scholar.AcademicTitle,
		&scholar.Biography,
		&scholar.IsActive,
		&scholar.CreatedAt,
		&scholar.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &scholar, nil
}

func (r *ScholarRepository) GetByUsername(ctx context.Context, username string) (*models.Scholar, error) {
	query := `
		SELECT scholar_id, username, email, password_hash, real_name, institution, research_field, academic_title, biography, is_active, created_at, updated_at
		FROM scholars
		WHERE username = $1
	`

	var scholar models.Scholar
	err := DB.QueryRow(ctx, query, username).Scan(
		&scholar.ScholarID,
		&scholar.Username,
		&scholar.Email,
		&scholar.PasswordHash,
		&scholar.RealName,
		&scholar.Institution,
		&scholar.ResearchField,
		&scholar.AcademicTitle,
		&scholar.Biography,
		&scholar.IsActive,
		&scholar.CreatedAt,
		&scholar.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &scholar, nil
}

func (r *ScholarRepository) List(ctx context.Context, page, pageSize int) ([]*models.Scholar, int, error) {
	offset := (page - 1) * pageSize

	countQuery := `SELECT COUNT(*) FROM scholars WHERE is_active = true`
	var total int
	err := DB.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT scholar_id, username, email, real_name, institution, research_field, academic_title, biography, is_active, created_at, updated_at
		FROM scholars
		WHERE is_active = true
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := DB.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	scholars := make([]*models.Scholar, 0)
	for rows.Next() {
		var scholar models.Scholar
		err := rows.Scan(
			&scholar.ScholarID,
			&scholar.Username,
			&scholar.Email,
			&scholar.RealName,
			&scholar.Institution,
			&scholar.ResearchField,
			&scholar.AcademicTitle,
			&scholar.Biography,
			&scholar.IsActive,
			&scholar.CreatedAt,
			&scholar.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		scholars = append(scholars, &scholar)
	}

	return scholars, total, nil
}
