package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
)

var ErrVersionConflict = errors.New("version conflict: annotation has been modified by another user")

type AnnotationRepository struct{}

func NewAnnotationRepository() *AnnotationRepository {
	return &AnnotationRepository{}
}

func (r *AnnotationRepository) Create(ctx context.Context, annotation *models.Annotation) error {
	tx, err := DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO annotations (text_id, chapter_id, paragraph_id, scholar_id, annotation_type, 
			title, content, target_text, target_start, target_end, status, is_public)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING annotation_id, version, created_at, updated_at
	`

	err = tx.QueryRow(ctx, query,
		annotation.TextID,
		annotation.ChapterID,
		annotation.ParagraphID,
		annotation.ScholarID,
		annotation.AnnotationType,
		annotation.Title,
		annotation.Content,
		annotation.TargetText,
		annotation.TargetStart,
		annotation.TargetEnd,
		annotation.Status,
		annotation.IsPublic,
	).Scan(&annotation.AnnotationID, &annotation.Version, &annotation.CreatedAt, &annotation.UpdatedAt)
	if err != nil {
		return err
	}

	versionQuery := `
		INSERT INTO annotation_versions (annotation_id, scholar_id, version_number, title, content,
			target_text, target_start, target_end, change_summary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err = tx.Exec(ctx, versionQuery,
		annotation.AnnotationID,
		annotation.ScholarID,
		1,
		annotation.Title,
		annotation.Content,
		annotation.TargetText,
		annotation.TargetStart,
		annotation.TargetEnd,
		"初始版本",
		annotation.CreatedAt,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AnnotationRepository) Update(ctx context.Context, annotation *models.Annotation, changeSummary string) error {
	tx, err := DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	err = tx.QueryRow(ctx, `
		SELECT version FROM annotations WHERE annotation_id = $1
	`, annotation.AnnotationID).Scan(&currentVersion)
	if err != nil {
		return err
	}

	if currentVersion != annotation.Version {
		return ErrVersionConflict
	}

	newVersion := currentVersion + 1

	query := `
		UPDATE annotations
		SET annotation_type = $1,
		    title = $2,
		    content = $3,
		    target_text = $4,
		    target_start = $5,
		    target_end = $6,
		    status = $7,
		    is_public = $8,
		    version = $9,
		    updated_at = CURRENT_TIMESTAMP
		WHERE annotation_id = $10 AND version = $11
		RETURNING version, updated_at
	`

	result, err := tx.Exec(ctx, query,
		annotation.AnnotationType,
		annotation.Title,
		annotation.Content,
		annotation.TargetText,
		annotation.TargetStart,
		annotation.TargetEnd,
		annotation.Status,
		annotation.IsPublic,
		newVersion,
		annotation.AnnotationID,
		annotation.Version,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrVersionConflict
	}

	annotation.Version = newVersion

	_, err = tx.Exec(ctx, `
		UPDATE annotation_versions
		SET change_summary = $1
		WHERE annotation_id = $2 AND version_number = $3
	`, changeSummary, annotation.AnnotationID, currentVersion)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AnnotationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Annotation, error) {
	query := `
		SELECT a.annotation_id, a.text_id, a.chapter_id, a.paragraph_id, a.scholar_id, a.annotation_type,
		       a.title, a.content, a.target_text, a.target_start, a.target_end, a.status, a.is_public,
		       a.version, a.created_at, a.updated_at,
		       s.scholar_id, s.username, s.real_name, s.institution
		FROM annotations a
		LEFT JOIN scholars s ON a.scholar_id = s.scholar_id
		WHERE a.annotation_id = $1
	`

	var annotation models.Annotation
	var scholar models.Scholar
	err := DB.QueryRow(ctx, query, id).Scan(
		&annotation.AnnotationID,
		&annotation.TextID,
		&annotation.ChapterID,
		&annotation.ParagraphID,
		&annotation.ScholarID,
		&annotation.AnnotationType,
		&annotation.Title,
		&annotation.Content,
		&annotation.TargetText,
		&annotation.TargetStart,
		&annotation.TargetEnd,
		&annotation.Status,
		&annotation.IsPublic,
		&annotation.Version,
		&annotation.CreatedAt,
		&annotation.UpdatedAt,
		&scholar.ScholarID,
		&scholar.Username,
		&scholar.RealName,
		&scholar.Institution,
	)
	if err != nil {
		return nil, err
	}

	annotation.Scholar = &scholar
	return &annotation, nil
}

func (r *AnnotationRepository) GetByTextID(ctx context.Context, textID uuid.UUID, page, pageSize int) ([]*models.Annotation, int, error) {
	offset := (page - 1) * pageSize

	countQuery := `SELECT COUNT(*) FROM annotations WHERE text_id = $1 AND is_public = true`
	var total int
	err := DB.QueryRow(ctx, countQuery, textID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT a.annotation_id, a.text_id, a.chapter_id, a.paragraph_id, a.scholar_id, a.annotation_type,
		       a.title, a.content, a.target_text, a.target_start, a.target_end, a.status, a.is_public,
		       a.version, a.created_at, a.updated_at,
		       s.scholar_id, s.username, s.real_name, s.institution
		FROM annotations a
		LEFT JOIN scholars s ON a.scholar_id = s.scholar_id
		WHERE a.text_id = $1 AND a.is_public = true
		ORDER BY a.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := DB.Query(ctx, query, textID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	annotations := make([]*models.Annotation, 0)
	for rows.Next() {
		var a models.Annotation
		var scholar models.Scholar
		err := rows.Scan(
			&a.AnnotationID,
			&a.TextID,
			&a.ChapterID,
			&a.ParagraphID,
			&a.ScholarID,
			&a.AnnotationType,
			&a.Title,
			&a.Content,
			&a.TargetText,
			&a.TargetStart,
			&a.TargetEnd,
			&a.Status,
			&a.IsPublic,
			&a.Version,
			&a.CreatedAt,
			&a.UpdatedAt,
			&scholar.ScholarID,
			&scholar.Username,
			&scholar.RealName,
			&scholar.Institution,
		)
		if err != nil {
			return nil, 0, err
		}
		a.Scholar = &scholar
		annotations = append(annotations, &a)
	}

	return annotations, total, nil
}

func (r *AnnotationRepository) GetByChapterID(ctx context.Context, chapterID uuid.UUID) ([]*models.Annotation, error) {
	query := `
		SELECT a.annotation_id, a.text_id, a.chapter_id, a.paragraph_id, a.scholar_id, a.annotation_type,
		       a.title, a.content, a.target_text, a.target_start, a.target_end, a.status, a.is_public,
		       a.version, a.created_at, a.updated_at,
		       s.scholar_id, s.username, s.real_name, s.institution
		FROM annotations a
		LEFT JOIN scholars s ON a.scholar_id = s.scholar_id
		WHERE a.chapter_id = $1 AND a.is_public = true
		ORDER BY a.target_start ASC, a.created_at DESC
	`

	rows, err := DB.Query(ctx, query, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	annotations := make([]*models.Annotation, 0)
	for rows.Next() {
		var a models.Annotation
		var scholar models.Scholar
		err := rows.Scan(
			&a.AnnotationID,
			&a.TextID,
			&a.ChapterID,
			&a.ParagraphID,
			&a.ScholarID,
			&a.AnnotationType,
			&a.Title,
			&a.Content,
			&a.TargetText,
			&a.TargetStart,
			&a.TargetEnd,
			&a.Status,
			&a.IsPublic,
			&a.Version,
			&a.CreatedAt,
			&a.UpdatedAt,
			&scholar.ScholarID,
			&scholar.Username,
			&scholar.RealName,
			&scholar.Institution,
		)
		if err != nil {
			return nil, err
		}
		a.Scholar = &scholar
		annotations = append(annotations, &a)
	}

	return annotations, nil
}

type AnnotationVersionRepository struct{}

func NewAnnotationVersionRepository() *AnnotationVersionRepository {
	return &AnnotationVersionRepository{}
}

func (r *AnnotationVersionRepository) GetByAnnotationID(ctx context.Context, annotationID uuid.UUID) ([]*models.AnnotationVersion, error) {
	query := `
		SELECT v.version_id, v.annotation_id, v.scholar_id, v.version_number, v.title, v.content,
		       v.target_text, v.target_start, v.target_end, v.change_summary, v.created_at,
		       s.scholar_id, s.username, s.real_name, s.institution
		FROM annotation_versions v
		LEFT JOIN scholars s ON v.scholar_id = s.scholar_id
		WHERE v.annotation_id = $1
		ORDER BY v.version_number DESC
	`

	rows, err := DB.Query(ctx, query, annotationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := make([]*models.AnnotationVersion, 0)
	for rows.Next() {
		var v models.AnnotationVersion
		var scholar models.Scholar
		err := rows.Scan(
			&v.VersionID,
			&v.AnnotationID,
			&v.ScholarID,
			&v.VersionNumber,
			&v.Title,
			&v.Content,
			&v.TargetText,
			&v.TargetStart,
			&v.TargetEnd,
			&v.ChangeSummary,
			&v.CreatedAt,
			&scholar.ScholarID,
			&scholar.Username,
			&scholar.RealName,
			&scholar.Institution,
		)
		if err != nil {
			return nil, err
		}
		v.Scholar = &scholar
		versions = append(versions, &v)
	}

	return versions, nil
}

func (r *AnnotationVersionRepository) GetByVersionNumber(ctx context.Context, annotationID uuid.UUID, versionNumber int) (*models.AnnotationVersion, error) {
	query := `
		SELECT v.version_id, v.annotation_id, v.scholar_id, v.version_number, v.title, v.content,
		       v.target_text, v.target_start, v.target_end, v.change_summary, v.created_at,
		       s.scholar_id, s.username, s.real_name, s.institution
		FROM annotation_versions v
		LEFT JOIN scholars s ON v.scholar_id = s.scholar_id
		WHERE v.annotation_id = $1 AND v.version_number = $2
	`

	var v models.AnnotationVersion
	var scholar models.Scholar
	err := DB.QueryRow(ctx, query, annotationID, versionNumber).Scan(
		&v.VersionID,
		&v.AnnotationID,
		&v.ScholarID,
		&v.VersionNumber,
		&v.Title,
		&v.Content,
		&v.TargetText,
		&v.TargetStart,
		&v.TargetEnd,
		&v.ChangeSummary,
		&v.CreatedAt,
		&scholar.ScholarID,
		&scholar.Username,
		&scholar.RealName,
		&scholar.Institution,
	)
	if err != nil {
		return nil, err
	}

	v.Scholar = &scholar
	return &v, nil
}
