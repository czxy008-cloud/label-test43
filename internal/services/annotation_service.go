package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/sergi/go-diff/diffmatchpatch"
	"ancient-texts-platform/internal/models"
	"ancient-texts-platform/internal/repository"
)

type AnnotationService struct {
	annotationRepo        *repository.AnnotationRepository
	annotationVersionRepo *repository.AnnotationVersionRepository
	dmp                   *diffmatchpatch.DiffMatchPatch
}

func NewAnnotationService() *AnnotationService {
	return &AnnotationService{
		annotationRepo:        repository.NewAnnotationRepository(),
		annotationVersionRepo: repository.NewAnnotationVersionRepository(),
		dmp:                   diffmatchpatch.New(),
	}
}

func (s *AnnotationService) CreateAnnotation(ctx context.Context, req *models.AnnotationCreateRequest, scholarID uuid.UUID) (*models.Annotation, error) {
	annotation := &models.Annotation{
		TextID:         req.TextID,
		ChapterID:      req.ChapterID,
		ParagraphID:    req.ParagraphID,
		ScholarID:      scholarID,
		AnnotationType: req.AnnotationType,
		Title:          req.Title,
		Content:        req.Content,
		TargetText:     req.TargetText,
		TargetStart:    req.TargetStart,
		TargetEnd:      req.TargetEnd,
		Status:         "PUBLISHED",
		IsPublic:       req.IsPublic,
		Version:        1,
	}

	if err := s.annotationRepo.Create(ctx, annotation); err != nil {
		return nil, fmt.Errorf("创建标注失败: %w", err)
	}

	return annotation, nil
}

func (s *AnnotationService) UpdateAnnotation(ctx context.Context, req *models.AnnotationUpdateRequest, scholarID uuid.UUID) (*models.Annotation, error) {
	existing, err := s.annotationRepo.GetByID(ctx, req.AnnotationID)
	if err != nil {
		return nil, fmt.Errorf("获取标注失败: %w", err)
	}

	if existing.ScholarID != scholarID {
		return nil, errors.New("无权限修改此标注")
	}

	annotation := &models.Annotation{
		AnnotationID:   req.AnnotationID,
		TextID:         existing.TextID,
		ChapterID:      existing.ChapterID,
		ParagraphID:    existing.ParagraphID,
		ScholarID:      scholarID,
		AnnotationType: req.AnnotationType,
		Title:          req.Title,
		Content:        req.Content,
		TargetText:     req.TargetText,
		TargetStart:    req.TargetStart,
		TargetEnd:      req.TargetEnd,
		Status:         req.Status,
		IsPublic:       req.IsPublic,
		Version:        req.Version,
	}

	if err := s.annotationRepo.Update(ctx, annotation, req.ChangeSummary); err != nil {
		if errors.Is(err, repository.ErrVersionConflict) {
			return nil, errors.New("标注已被其他用户修改，请刷新后重试")
		}
		return nil, fmt.Errorf("更新标注失败: %w", err)
	}

	return annotation, nil
}

func (s *AnnotationService) GetAnnotation(ctx context.Context, id uuid.UUID) (*models.Annotation, error) {
	return s.annotationRepo.GetByID(ctx, id)
}

func (s *AnnotationService) GetAnnotationsByText(ctx context.Context, textID uuid.UUID, page, pageSize int) ([]*models.Annotation, int, error) {
	return s.annotationRepo.GetByTextID(ctx, textID, page, pageSize)
}

func (s *AnnotationService) GetAnnotationsByChapter(ctx context.Context, chapterID uuid.UUID) ([]*models.Annotation, error) {
	return s.annotationRepo.GetByChapterID(ctx, chapterID)
}

func (s *AnnotationService) GetAnnotationVersions(ctx context.Context, annotationID uuid.UUID) ([]*models.AnnotationVersion, error) {
	return s.annotationVersionRepo.GetByAnnotationID(ctx, annotationID)
}

func (s *AnnotationService) GetVersionDiff(ctx context.Context, annotationID uuid.UUID, oldVersion, newVersion int) (*models.VersionDiff, error) {
	if oldVersion >= newVersion {
		return nil, errors.New("旧版本号必须小于新版本号")
	}

	current, err := s.annotationRepo.GetByID(ctx, annotationID)
	if err != nil {
		return nil, fmt.Errorf("获取当前标注失败: %w", err)
	}

	var oldVerTitle, oldVerTargetText, oldVerContent string
	if oldVersion == current.Version {
		oldVerTitle = current.Title
		oldVerTargetText = current.TargetText
		oldVerContent = current.Content
	} else {
		oldVer, err := s.annotationVersionRepo.GetByVersionNumber(ctx, annotationID, oldVersion)
		if err != nil {
			return nil, fmt.Errorf("获取旧版本失败: %w", err)
		}
		oldVerTitle = oldVer.Title
		oldVerTargetText = oldVer.TargetText
		oldVerContent = oldVer.Content
	}

	var newVerTitle, newVerTargetText, newVerContent string
	if newVersion == current.Version {
		newVerTitle = current.Title
		newVerTargetText = current.TargetText
		newVerContent = current.Content
	} else {
		newVer, err := s.annotationVersionRepo.GetByVersionNumber(ctx, annotationID, newVersion)
		if err != nil {
			return nil, fmt.Errorf("获取新版本失败: %w", err)
		}
		newVerTitle = newVer.Title
		newVerTargetText = newVer.TargetText
		newVerContent = newVer.Content
	}

	convertDiff := func(diffs []diffmatchpatch.Diff) []models.DiffChunk {
		chunks := make([]models.DiffChunk, 0, len(diffs))
		oldPos := 0
		newPos := 0

		for _, diff := range diffs {
			chunk := models.DiffChunk{
				Content: diff.Text,
			}

			switch diff.Type {
			case diffmatchpatch.DiffEqual:
				chunk.Type = "equal"
				chunk.OldPos = oldPos
				chunk.NewPos = newPos
				oldPos += len(diff.Text)
				newPos += len(diff.Text)
			case diffmatchpatch.DiffInsert:
				chunk.Type = "insert"
				chunk.NewPos = newPos
				newPos += len(diff.Text)
			case diffmatchpatch.DiffDelete:
				chunk.Type = "delete"
				chunk.OldPos = oldPos
				oldPos += len(diff.Text)
			}

			chunks = append(chunks, chunk)
		}

		return chunks
	}

	titleDiffs := s.dmp.DiffMain(oldVerTitle, newVerTitle, true)
	targetTextDiffs := s.dmp.DiffMain(oldVerTargetText, newVerTargetText, true)
	contentDiffs := s.dmp.DiffMain(oldVerContent, newVerContent, true)

	titleChanges := convertDiff(titleDiffs)
	targetTextChanges := convertDiff(targetTextDiffs)
	contentChanges := convertDiff(contentDiffs)

	return &models.VersionDiff{
		OldVersion:        oldVersion,
		NewVersion:        newVersion,
		TitleChanges:      titleChanges,
		TargetTextChanges: targetTextChanges,
		ContentChanges:    contentChanges,
	}, nil
}

func (s *AnnotationService) RestoreVersion(ctx context.Context, annotationID uuid.UUID, versionNumber int, scholarID uuid.UUID, reason string) (*models.Annotation, error) {
	version, err := s.annotationVersionRepo.GetByVersionNumber(ctx, annotationID, versionNumber)
	if err != nil {
		return nil, fmt.Errorf("获取版本失败: %w", err)
	}

	current, err := s.annotationRepo.GetByID(ctx, annotationID)
	if err != nil {
		return nil, fmt.Errorf("获取当前标注失败: %w", err)
	}

	if current.ScholarID != scholarID {
		return nil, errors.New("无权限恢复此标注")
	}

	annotation := &models.Annotation{
		AnnotationID:   annotationID,
		TextID:         current.TextID,
		ChapterID:      current.ChapterID,
		ParagraphID:    current.ParagraphID,
		ScholarID:      scholarID,
		AnnotationType: current.AnnotationType,
		Title:          version.Title,
		Content:        version.Content,
		TargetText:     version.TargetText,
		TargetStart:    version.TargetStart,
		TargetEnd:      version.TargetEnd,
		Status:         current.Status,
		IsPublic:       current.IsPublic,
		Version:        current.Version,
	}

	changeSummary := fmt.Sprintf("恢复到版本 %d: %s", versionNumber, reason)
	if err := s.annotationRepo.Update(ctx, annotation, changeSummary); err != nil {
		if errors.Is(err, repository.ErrVersionConflict) {
			return nil, errors.New("标注已被其他用户修改，请刷新后重试")
		}
		return nil, fmt.Errorf("恢复版本失败: %w", err)
	}

	return annotation, nil
}
