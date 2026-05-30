package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
)

type TextRepository struct{}

func NewTextRepository() *TextRepository {
	return &TextRepository{}
}

func (r *TextRepository) Create(ctx context.Context, text *models.Text) error {
	query := `
		INSERT INTO texts (title, original_title, author, author_dynasty, text_type, dynasty, publication_year, 
			source_library, call_number, edition, language, description, file_path, is_public, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING text_id, created_at, updated_at, total_chapters, total_words
	`

	err := DB.QueryRow(ctx, query,
		text.Title,
		text.OriginalTitle,
		text.Author,
		text.AuthorDynasty,
		text.TextType,
		text.Dynasty,
		text.PublicationYear,
		text.SourceLibrary,
		text.CallNumber,
		text.Edition,
		text.Language,
		text.Description,
		text.FilePath,
		text.IsPublic,
		text.UploadedBy,
	).Scan(&text.TextID, &text.CreatedAt, &text.UpdatedAt, &text.TotalChapters, &text.TotalWords)

	return err
}

func (r *TextRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Text, error) {
	query := `
		SELECT text_id, title, original_title, author, author_dynasty, text_type, dynasty, publication_year,
			source_library, call_number, edition, language, description, file_path, total_chapters, total_words,
			is_public, uploaded_by, created_at, updated_at
		FROM texts
		WHERE text_id = $1
	`

	var text models.Text
	err := DB.QueryRow(ctx, query, id).Scan(
		&text.TextID,
		&text.Title,
		&text.OriginalTitle,
		&text.Author,
		&text.AuthorDynasty,
		&text.TextType,
		&text.Dynasty,
		&text.PublicationYear,
		&text.SourceLibrary,
		&text.CallNumber,
		&text.Edition,
		&text.Language,
		&text.Description,
		&text.FilePath,
		&text.TotalChapters,
		&text.TotalWords,
		&text.IsPublic,
		&text.UploadedBy,
		&text.CreatedAt,
		&text.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &text, nil
}

func (r *TextRepository) Search(ctx context.Context, keyword string, page, pageSize int) ([]*models.Text, int, error) {
	offset := (page - 1) * pageSize
	keyword = strings.TrimSpace(keyword)

	countQuery := `
		SELECT COUNT(DISTINCT t.text_id) FROM texts t
		LEFT JOIN chapters c ON t.text_id = c.text_id
		WHERE t.is_public = true 
		AND (t.text_search_vector @@ plainto_tsquery('simple', $1)
		     OR c.content_search_vector @@ plainto_tsquery('simple', $1))
	`
	var total int
	err := DB.QueryRow(ctx, countQuery, keyword).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT DISTINCT t.text_id, t.title, t.original_title, t.author, t.author_dynasty, t.text_type, t.dynasty, t.publication_year,
			t.source_library, t.call_number, t.edition, t.language, t.description, t.file_path, t.total_chapters, t.total_words,
			t.is_public, t.uploaded_by, t.created_at, t.updated_at
		FROM texts t
		LEFT JOIN chapters c ON t.text_id = c.text_id
		WHERE t.is_public = true
		AND (t.text_search_vector @@ plainto_tsquery('simple', $1)
		     OR c.content_search_vector @@ plainto_tsquery('simple', $1))
		ORDER BY GREATEST(
		    ts_rank(t.text_search_vector, plainto_tsquery('simple', $1)),
		    COALESCE((SELECT MAX(ts_rank(c2.content_search_vector, plainto_tsquery('simple', $1)))
		              FROM chapters c2 WHERE c2.text_id = t.text_id), 0)
		) DESC, t.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := DB.Query(ctx, query, keyword, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	texts := make([]*models.Text, 0)
	for rows.Next() {
		var text models.Text
		err := rows.Scan(
			&text.TextID,
			&text.Title,
			&text.OriginalTitle,
			&text.Author,
			&text.AuthorDynasty,
			&text.TextType,
			&text.Dynasty,
			&text.PublicationYear,
			&text.SourceLibrary,
			&text.CallNumber,
			&text.Edition,
			&text.Language,
			&text.Description,
			&text.FilePath,
			&text.TotalChapters,
			&text.TotalWords,
			&text.IsPublic,
			&text.UploadedBy,
			&text.CreatedAt,
			&text.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		texts = append(texts, &text)
	}

	return texts, total, nil
}

func (r *TextRepository) UpdateStats(ctx context.Context, textID uuid.UUID) error {
	query := `
		UPDATE texts
		SET total_chapters = (
			SELECT COUNT(*) FROM chapters WHERE text_id = $1
		),
		total_words = (
			SELECT COALESCE(SUM(word_count), 0) FROM chapters WHERE text_id = $1
		),
		updated_at = CURRENT_TIMESTAMP
		WHERE text_id = $1
	`

	_, err := DB.Exec(ctx, query, textID)
	return err
}

func (r *TextRepository) List(ctx context.Context, page, pageSize int, textType, dynasty string) ([]*models.Text, int, error) {
	offset := (page - 1) * pageSize

	whereConditions := []string{"is_public = true"}
	params := []interface{}{}
	paramIndex := 1

	if textType != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("text_type = $%d", paramIndex))
		params = append(params, textType)
		paramIndex++
	}

	if dynasty != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("dynasty = $%d", paramIndex))
		params = append(params, dynasty)
		paramIndex++
	}

	whereClause := "WHERE " + strings.Join(whereConditions, " AND ")

	countQuery := `SELECT COUNT(*) FROM texts ` + whereClause
	var total int
	err := DB.QueryRow(ctx, countQuery, params...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	limitOffset := fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
	params = append(params, pageSize, offset)

	query := `
		SELECT text_id, title, original_title, author, author_dynasty, text_type, dynasty, publication_year,
			source_library, call_number, edition, language, description, file_path, total_chapters, total_words,
			is_public, uploaded_by, created_at, updated_at
		FROM texts
		` + whereClause + `
		ORDER BY created_at DESC
		` + limitOffset

	rows, err := DB.Query(ctx, query, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	texts := make([]*models.Text, 0)
	for rows.Next() {
		var text models.Text
		err := rows.Scan(
			&text.TextID,
			&text.Title,
			&text.OriginalTitle,
			&text.Author,
			&text.AuthorDynasty,
			&text.TextType,
			&text.Dynasty,
			&text.PublicationYear,
			&text.SourceLibrary,
			&text.CallNumber,
			&text.Edition,
			&text.Language,
			&text.Description,
			&text.FilePath,
			&text.TotalChapters,
			&text.TotalWords,
			&text.IsPublic,
			&text.UploadedBy,
			&text.CreatedAt,
			&text.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		texts = append(texts, &text)
	}

	return texts, total, nil
}

func (r *TextRepository) Delete(ctx context.Context, textID uuid.UUID) error {
	tx, err := DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM annotation_versions WHERE annotation_id IN (SELECT annotation_id FROM annotations WHERE text_id = $1)`, textID); err != nil {
		return fmt.Errorf("删除标注版本失败: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM annotations WHERE text_id = $1`, textID); err != nil {
		return fmt.Errorf("删除标注失败: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM paragraphs WHERE text_id = $1`, textID); err != nil {
		return fmt.Errorf("删除段落失败: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM chapters WHERE text_id = $1`, textID); err != nil {
		return fmt.Errorf("删除章节失败: %w", err)
	}

	result, err := tx.Exec(ctx, `DELETE FROM texts WHERE text_id = $1`, textID)
	if err != nil {
		return fmt.Errorf("删除文献失败: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("文献不存在")
	}

	return tx.Commit(ctx)
}
