package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
	"ancient-texts-platform/internal/repository"
	"ancient-texts-platform/pkg/utils"
)

type TextService struct {
	textRepo      *repository.TextRepository
	chapterRepo   *repository.ChapterRepository
	paragraphRepo *repository.ParagraphRepository
	uploadPath    string
}

func NewTextService() *TextService {
	return &TextService{
		textRepo:      repository.NewTextRepository(),
		chapterRepo:   repository.NewChapterRepository(),
		paragraphRepo: repository.NewParagraphRepository(),
		uploadPath:    getUploadPath(),
	}
}

func getUploadPath() string {
	path := os.Getenv("UPLOAD_PATH")
	if path == "" {
		path = "./uploads"
	}
	os.MkdirAll(path, 0755)
	return path
}

func (s *TextService) UploadText(ctx context.Context, req *models.TextUploadRequest, file *multipart.FileHeader, uploadedBy uuid.UUID) (*models.Text, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".txt" && ext != ".pdf" {
		return nil, fmt.Errorf("不支持的文件格式，仅支持 .txt 和 .pdf")
	}

	savedPath, err := s.saveUploadedFile(file)
	if err != nil {
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}

	var content string
	if ext == ".txt" {
		data, err := os.ReadFile(savedPath)
		if err != nil {
			return nil, fmt.Errorf("读取文件失败: %w", err)
		}
		encoding := utils.DetectEncoding(data)
		content, err = utils.ConvertToUTF8(data, encoding)
		if err != nil {
			return nil, fmt.Errorf("编码转换失败: %w", err)
		}
	} else {
		content, err = utils.ExtractTextFromPDF(savedPath)
		if err != nil {
			return nil, fmt.Errorf("PDF解析失败: %w", err)
		}
	}

	parsedChapters, err := utils.ParseContent(content)
	if err != nil {
		return nil, fmt.Errorf("内容解析失败: %w", err)
	}

	text := &models.Text{
		Title:         req.Title,
		OriginalTitle: req.Title,
		Author:        req.Author,
		TextType:      req.TextType,
		Dynasty:       req.Dynasty,
		Description:   req.Description,
		SourceLibrary: req.SourceLibrary,
		CallNumber:    req.CallNumber,
		Language:      "Classical Chinese",
		FilePath:      savedPath,
		IsPublic:      true,
		UploadedBy:    uploadedBy,
	}

	if err := s.textRepo.Create(ctx, text); err != nil {
		return nil, fmt.Errorf("创建文献记录失败: %w", err)
	}

	if err := s.processChapters(ctx, text.TextID, parsedChapters); err != nil {
		return nil, fmt.Errorf("处理章节失败: %w", err)
	}

	if err := s.textRepo.UpdateStats(ctx, text.TextID); err != nil {
		return nil, fmt.Errorf("更新统计数据失败: %w", err)
	}

	return s.textRepo.GetByID(ctx, text.TextID)
}

func (s *TextService) saveUploadedFile(file *multipart.FileHeader) (string, error) {
	filename := fmt.Sprintf("%s_%s", uuid.New().String(), utils.SanitizeFileName(file.Filename))
	savedPath := filepath.Join(s.uploadPath, filename)

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(savedPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return savedPath, nil
}

func (s *TextService) processChapters(ctx context.Context, textID uuid.UUID, parsedChapters []*utils.Chapter) error {
	for _, pc := range parsedChapters {
		chapter := &models.Chapter{
			TextID:        textID,
			ChapterNumber: pc.Order,
			ChapterTitle:  pc.Title,
			Content:       pc.Content,
			WordCount:     utils.CountWords(pc.Content),
			SequenceOrder: pc.Order,
		}

		if err := s.chapterRepo.Create(ctx, chapter); err != nil {
			return fmt.Errorf("创建章节失败: %w", err)
		}

		paragraphs := utils.SplitIntoParagraphs(pc.Content)
		if len(paragraphs) > 0 {
			var modelParagraphs []*models.Paragraph
			for i, p := range paragraphs {
				modelParagraphs = append(modelParagraphs, &models.Paragraph{
					ChapterID:     chapter.ChapterID,
					TextID:        textID,
					ParagraphNum:  i + 1,
					Content:       p.Content,
					StartPosition: p.StartPosition,
					EndPosition:   p.EndPosition,
				})
			}

			if err := s.paragraphRepo.CreateBatch(ctx, modelParagraphs); err != nil {
				return fmt.Errorf("创建段落失败: %w", err)
			}
		}
	}

	return nil
}

func (s *TextService) GetText(ctx context.Context, id uuid.UUID) (*models.Text, error) {
	return s.textRepo.GetByID(ctx, id)
}

func (s *TextService) ListTexts(ctx context.Context, page, pageSize int, textType, dynasty string) ([]*models.Text, int, error) {
	return s.textRepo.List(ctx, page, pageSize, textType, dynasty)
}

func (s *TextService) SearchTexts(ctx context.Context, keyword string, page, pageSize int) ([]*models.Text, int, error) {
	return s.textRepo.Search(ctx, keyword, page, pageSize)
}

func (s *TextService) GetChapters(ctx context.Context, textID uuid.UUID) ([]*models.Chapter, error) {
	return s.chapterRepo.GetByTextID(ctx, textID)
}

func (s *TextService) GetChapter(ctx context.Context, chapterID uuid.UUID) (*models.Chapter, error) {
	return s.chapterRepo.GetByID(ctx, chapterID)
}

func (s *TextService) GetParagraphs(ctx context.Context, chapterID uuid.UUID) ([]*models.Paragraph, error) {
	return s.paragraphRepo.GetByChapterID(ctx, chapterID)
}

func (s *TextService) DeleteText(ctx context.Context, textID, scholarID uuid.UUID) error {
	text, err := s.textRepo.GetByID(ctx, textID)
	if err != nil {
		return fmt.Errorf("获取文献信息失败: %w", err)
	}

	if text.UploadedBy != scholarID {
		return errors.New("无权限删除此文献")
	}

	if err := s.textRepo.Delete(ctx, textID); err != nil {
		return fmt.Errorf("删除文献失败: %w", err)
	}

	if text.FilePath != "" {
		os.Remove(text.FilePath)
	}

	return nil
}

func (s *TextService) DeleteChapter(ctx context.Context, chapterID, scholarID uuid.UUID) error {
	chapter, err := s.chapterRepo.GetByID(ctx, chapterID)
	if err != nil {
		return fmt.Errorf("获取章节信息失败: %w", err)
	}

	text, err := s.textRepo.GetByID(ctx, chapter.TextID)
	if err != nil {
		return fmt.Errorf("获取文献信息失败: %w", err)
	}

	if text.UploadedBy != scholarID {
		return errors.New("无权限删除此章节")
	}

	if err := s.chapterRepo.Delete(ctx, chapterID); err != nil {
		return fmt.Errorf("删除章节失败: %w", err)
	}

	if err := s.textRepo.UpdateStats(ctx, chapter.TextID); err != nil {
		return fmt.Errorf("更新文献统计数据失败: %w", err)
	}

	return nil
}
