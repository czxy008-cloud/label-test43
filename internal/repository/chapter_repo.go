package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"ancient-texts-platform/internal/models"
)

type ChapterRepository struct{}

func NewChapterRepository() *ChapterRepository {
	return &ChapterRepository{}
}

func (r *ChapterRepository) Create(ctx context.Context, chapter *models.Chapter) error {
	query := `
		INSERT INTO chapters (text_id, chapter_number, chapter_title, volume_number, juan_number, 
			page_start, page_end, content, word_count, sequence_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING chapter_id, created_at, updated_at
	`

	err := DB.QueryRow(ctx, query,
		chapter.TextID,
		chapter.ChapterNumber,
		chapter.ChapterTitle,
		chapter.VolumeNumber,
		chapter.JuanNumber,
		chapter.PageStart,
		chapter.PageEnd,
		chapter.Content,
		chapter.WordCount,
		chapter.SequenceOrder,
	).Scan(&chapter.ChapterID, &chapter.CreatedAt, &chapter.UpdatedAt)

	return err
}

func (r *ChapterRepository) CreateBatch(ctx context.Context, chapters []*models.Chapter) error {
	batch := &pgx.Batch{}
	for _, chapter := range chapters {
		batch.Queue(`
			INSERT INTO chapters (text_id, chapter_number, chapter_title, volume_number, juan_number, 
				page_start, page_end, content, word_count, sequence_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING chapter_id, created_at, updated_at
		`,
			chapter.TextID,
			chapter.ChapterNumber,
			chapter.ChapterTitle,
			chapter.VolumeNumber,
			chapter.JuanNumber,
			chapter.PageStart,
			chapter.PageEnd,
			chapter.Content,
			chapter.WordCount,
			chapter.SequenceOrder,
		)
	}

	br := DB.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(chapters); i++ {
		err := br.QueryRow().Scan(&chapters[i].ChapterID, &chapters[i].CreatedAt, &chapters[i].UpdatedAt)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *ChapterRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Chapter, error) {
	query := `
		SELECT chapter_id, text_id, chapter_number, chapter_title, volume_number, juan_number,
			page_start, page_end, content, word_count, sequence_order, created_at, updated_at
		FROM chapters
		WHERE chapter_id = $1
	`

	var chapter models.Chapter
	err := DB.QueryRow(ctx, query, id).Scan(
		&chapter.ChapterID,
		&chapter.TextID,
		&chapter.ChapterNumber,
		&chapter.ChapterTitle,
		&chapter.VolumeNumber,
		&chapter.JuanNumber,
		&chapter.PageStart,
		&chapter.PageEnd,
		&chapter.Content,
		&chapter.WordCount,
		&chapter.SequenceOrder,
		&chapter.CreatedAt,
		&chapter.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &chapter, nil
}

func (r *ChapterRepository) GetByTextID(ctx context.Context, textID uuid.UUID) ([]*models.Chapter, error) {
	query := `
		SELECT chapter_id, text_id, chapter_number, chapter_title, volume_number, juan_number,
			page_start, page_end, content, word_count, sequence_order, created_at, updated_at
		FROM chapters
		WHERE text_id = $1
		ORDER BY sequence_order ASC
	`

	rows, err := DB.Query(ctx, query, textID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chapters := make([]*models.Chapter, 0)
	for rows.Next() {
		var chapter models.Chapter
		err := rows.Scan(
			&chapter.ChapterID,
			&chapter.TextID,
			&chapter.ChapterNumber,
			&chapter.ChapterTitle,
			&chapter.VolumeNumber,
			&chapter.JuanNumber,
			&chapter.PageStart,
			&chapter.PageEnd,
			&chapter.Content,
			&chapter.WordCount,
			&chapter.SequenceOrder,
			&chapter.CreatedAt,
			&chapter.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		chapters = append(chapters, &chapter)
	}

	return chapters, nil
}

type ParagraphRepository struct{}

func NewParagraphRepository() *ParagraphRepository {
	return &ParagraphRepository{}
}

func (r *ParagraphRepository) Create(ctx context.Context, paragraph *models.Paragraph) error {
	query := `
		INSERT INTO paragraphs (chapter_id, text_id, paragraph_num, content, start_position, end_position)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING paragraph_id, created_at
	`

	err := DB.QueryRow(ctx, query,
		paragraph.ChapterID,
		paragraph.TextID,
		paragraph.ParagraphNum,
		paragraph.Content,
		paragraph.StartPosition,
		paragraph.EndPosition,
	).Scan(&paragraph.ParagraphID, &paragraph.CreatedAt)

	return err
}

func (r *ParagraphRepository) CreateBatch(ctx context.Context, paragraphs []*models.Paragraph) error {
	batch := &pgx.Batch{}
	for _, p := range paragraphs {
		batch.Queue(`
			INSERT INTO paragraphs (chapter_id, text_id, paragraph_num, content, start_position, end_position)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING paragraph_id, created_at
		`,
			p.ChapterID,
			p.TextID,
			p.ParagraphNum,
			p.Content,
			p.StartPosition,
			p.EndPosition,
		)
	}

	br := DB.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(paragraphs); i++ {
		err := br.QueryRow().Scan(&paragraphs[i].ParagraphID, &paragraphs[i].CreatedAt)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *ParagraphRepository) GetByChapterID(ctx context.Context, chapterID uuid.UUID) ([]*models.Paragraph, error) {
	query := `
		SELECT paragraph_id, chapter_id, text_id, paragraph_num, content, start_position, end_position, created_at
		FROM paragraphs
		WHERE chapter_id = $1
		ORDER BY paragraph_num ASC
	`

	rows, err := DB.Query(ctx, query, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	paragraphs := make([]*models.Paragraph, 0)
	for rows.Next() {
		var p models.Paragraph
		err := rows.Scan(
			&p.ParagraphID,
			&p.ChapterID,
			&p.TextID,
			&p.ParagraphNum,
			&p.Content,
			&p.StartPosition,
			&p.EndPosition,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		paragraphs = append(paragraphs, &p)
	}

	return paragraphs, nil
}

func (r *ChapterRepository) Delete(ctx context.Context, chapterID uuid.UUID) error {
	tx, err := DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM annotation_versions WHERE annotation_id IN (SELECT annotation_id FROM annotations WHERE chapter_id = $1)`, chapterID); err != nil {
		return fmt.Errorf("删除标注版本失败: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM annotations WHERE chapter_id = $1`, chapterID); err != nil {
		return fmt.Errorf("删除标注失败: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM paragraphs WHERE chapter_id = $1`, chapterID); err != nil {
		return fmt.Errorf("删除段落失败: %w", err)
	}

	result, err := tx.Exec(ctx, `DELETE FROM chapters WHERE chapter_id = $1`, chapterID)
	if err != nil {
		return fmt.Errorf("删除章节失败: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("章节不存在")
	}

	return tx.Commit(ctx)
}
