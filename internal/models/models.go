package models

import (
	"time"

	"github.com/google/uuid"
)

type Scholar struct {
	ScholarID     uuid.UUID `json:"scholar_id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	RealName      string    `json:"real_name"`
	Institution   string    `json:"institution"`
	ResearchField string    `json:"research_field"`
	AcademicTitle string    `json:"academic_title"`
	Biography     string    `json:"biography"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Text struct {
	TextID          uuid.UUID `json:"text_id"`
	Title           string    `json:"title"`
	OriginalTitle   string    `json:"original_title"`
	Author          string    `json:"author"`
	AuthorDynasty   string    `json:"author_dynasty"`
	TextType        string    `json:"text_type"`
	Dynasty         string    `json:"dynasty"`
	PublicationYear string    `json:"publication_year"`
	SourceLibrary   string    `json:"source_library"`
	CallNumber      string    `json:"call_number"`
	Edition         string    `json:"edition"`
	Language        string    `json:"language"`
	Description     string    `json:"description"`
	FilePath        string    `json:"file_path,omitempty"`
	TotalChapters   int       `json:"total_chapters"`
	TotalWords      int64     `json:"total_words"`
	IsPublic        bool      `json:"is_public"`
	UploadedBy      uuid.UUID `json:"uploaded_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Chapter struct {
	ChapterID     uuid.UUID `json:"chapter_id"`
	TextID        uuid.UUID `json:"text_id"`
	ChapterNumber int       `json:"chapter_number"`
	ChapterTitle  string    `json:"chapter_title"`
	VolumeNumber  int       `json:"volume_number"`
	JuanNumber    int       `json:"juan_number"`
	PageStart     int       `json:"page_start"`
	PageEnd       int       `json:"page_end"`
	Content       string    `json:"content"`
	WordCount     int       `json:"word_count"`
	SequenceOrder int       `json:"sequence_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Paragraph struct {
	ParagraphID   uuid.UUID `json:"paragraph_id"`
	ChapterID     uuid.UUID `json:"chapter_id"`
	TextID        uuid.UUID `json:"text_id"`
	ParagraphNum  int       `json:"paragraph_num"`
	Content       string    `json:"content"`
	StartPosition int       `json:"start_position"`
	EndPosition   int       `json:"end_position"`
	CreatedAt     time.Time `json:"created_at"`
}

type AnnotationType string

const (
	AnnotationTypeComment         AnnotationType = "COMMENT"
	AnnotationTypeCollation       AnnotationType = "COLLATION"
	AnnotationTypeTranslation     AnnotationType = "TRANSLATION"
	AnnotationTypeEmendation      AnnotationType = "EMENDATION"
	AnnotationTypeInterpretation  AnnotationType = "INTERPRETATION"
	AnnotationTypeCrossReference  AnnotationType = "CROSS_REFERENCE"
)

type Annotation struct {
	AnnotationID   uuid.UUID      `json:"annotation_id"`
	TextID         uuid.UUID      `json:"text_id"`
	ChapterID      uuid.UUID      `json:"chapter_id"`
	ParagraphID    uuid.UUID      `json:"paragraph_id,omitempty"`
	ScholarID      uuid.UUID      `json:"scholar_id"`
	AnnotationType AnnotationType `json:"annotation_type"`
	Title          string         `json:"title"`
	Content        string         `json:"content"`
	TargetText     string         `json:"target_text"`
	TargetStart    int            `json:"target_start"`
	TargetEnd      int            `json:"target_end"`
	Status         string         `json:"status"`
	IsPublic       bool           `json:"is_public"`
	Version        int            `json:"version"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Scholar        *Scholar       `json:"scholar,omitempty"`
}

type AnnotationVersion struct {
	VersionID     uuid.UUID      `json:"version_id"`
	AnnotationID  uuid.UUID      `json:"annotation_id"`
	ScholarID     uuid.UUID      `json:"scholar_id"`
	VersionNumber int            `json:"version_number"`
	Title         string         `json:"title"`
	Content       string         `json:"content"`
	TargetText    string         `json:"target_text"`
	TargetStart   int            `json:"target_start"`
	TargetEnd     int            `json:"target_end"`
	ChangeSummary string         `json:"change_summary"`
	DiffContent   map[string]any `json:"diff_content,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	Scholar       *Scholar       `json:"scholar,omitempty"`
}

type VersionDiff struct {
	OldVersion       int         `json:"old_version"`
	NewVersion       int         `json:"new_version"`
	TitleChanges     []DiffChunk `json:"title_changes,omitempty"`
	TargetTextChanges []DiffChunk `json:"target_text_changes,omitempty"`
	ContentChanges   []DiffChunk `json:"content_changes"`
}

type DiffChunk struct {
	Type    string `json:"type"`
	Content string `json:"content"`
	OldPos  int    `json:"old_pos,omitempty"`
	NewPos  int    `json:"new_pos,omitempty"`
}

type TextUploadRequest struct {
	Title          string `json:"title" binding:"required"`
	Author         string `json:"author"`
	TextType       string `json:"text_type"`
	Dynasty        string `json:"dynasty"`
	Description    string `json:"description"`
	SourceLibrary  string `json:"source_library"`
	CallNumber     string `json:"call_number"`
}

type AnnotationCreateRequest struct {
	TextID         uuid.UUID      `json:"text_id" binding:"required"`
	ChapterID      uuid.UUID      `json:"chapter_id" binding:"required"`
	ParagraphID    uuid.UUID      `json:"paragraph_id"`
	AnnotationType AnnotationType `json:"annotation_type" binding:"required"`
	Title          string         `json:"title"`
	Content        string         `json:"content" binding:"required"`
	TargetText     string         `json:"target_text"`
	TargetStart    int            `json:"target_start"`
	TargetEnd      int            `json:"target_end"`
	IsPublic       bool           `json:"is_public"`
}

type AnnotationUpdateRequest struct {
	AnnotationID   uuid.UUID      `json:"annotation_id" binding:"required"`
	AnnotationType AnnotationType `json:"annotation_type"`
	Title          string         `json:"title"`
	Content        string         `json:"content" binding:"required"`
	TargetText     string         `json:"target_text"`
	TargetStart    int            `json:"target_start"`
	TargetEnd      int            `json:"target_end"`
	Status         string         `json:"status"`
	IsPublic       bool           `json:"is_public"`
	Version        int            `json:"version" binding:"required"`
	ChangeSummary  string         `json:"change_summary"`
}

type ScholarRegisterRequest struct {
	Username      string `json:"username" binding:"required,min=3,max=50"`
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required,min=6"`
	RealName      string `json:"real_name"`
	Institution   string `json:"institution"`
	ResearchField string `json:"research_field"`
	AcademicTitle string `json:"academic_title"`
}

type ScholarLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
