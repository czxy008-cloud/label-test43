package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"ancient-texts-platform/internal/models"
	"ancient-texts-platform/internal/repository"
)

type ScholarService struct {
	scholarRepo *repository.ScholarRepository
	jwtSecret   string
	jwtExpire   time.Duration
}

func NewScholarService() *ScholarService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-secret-key-change-in-production"
	}

	expireHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))
	if expireHours == 0 {
		expireHours = 24
	}

	return &ScholarService{
		scholarRepo: repository.NewScholarRepository(),
		jwtSecret:   secret,
		jwtExpire:   time.Duration(expireHours) * time.Hour,
	}
}

func (s *ScholarService) Register(ctx context.Context, req *models.ScholarRegisterRequest) (*models.Scholar, error) {
	_, err := s.scholarRepo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, errors.New("邮箱已被注册")
	}

	_, err = s.scholarRepo.GetByUsername(ctx, req.Username)
	if err == nil {
		return nil, errors.New("用户名已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	scholar := &models.Scholar{
		Username:      req.Username,
		Email:         req.Email,
		PasswordHash:  string(hashedPassword),
		RealName:      req.RealName,
		Institution:   req.Institution,
		ResearchField: req.ResearchField,
		AcademicTitle: req.AcademicTitle,
		IsActive:      true,
	}

	if err := s.scholarRepo.Create(ctx, scholar); err != nil {
		return nil, fmt.Errorf("创建学者账户失败: %w", err)
	}

	return scholar, nil
}

func (s *ScholarService) Login(ctx context.Context, req *models.ScholarLoginRequest) (string, *models.Scholar, error) {
	scholar, err := s.scholarRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", nil, errors.New("邮箱或密码错误")
	}

	if !scholar.IsActive {
		return "", nil, errors.New("账户已被禁用")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(scholar.PasswordHash), []byte(req.Password)); err != nil {
		return "", nil, errors.New("邮箱或密码错误")
	}

	token, err := s.generateToken(scholar.ScholarID)
	if err != nil {
		return "", nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	return token, scholar, nil
}

func (s *ScholarService) generateToken(scholarID uuid.UUID) (string, error) {
	claims := jwt.MapClaims{
		"scholar_id": scholarID.String(),
		"exp":        time.Now().Add(s.jwtExpire).Unix(),
		"iat":        time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *ScholarService) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		scholarIDStr, ok := claims["scholar_id"].(string)
		if !ok {
			return uuid.Nil, errors.New("invalid token claims")
		}

		scholarID, err := uuid.Parse(scholarIDStr)
		if err != nil {
			return uuid.Nil, errors.New("invalid scholar id")
		}

		return scholarID, nil
	}

	return uuid.Nil, errors.New("invalid token")
}

func (s *ScholarService) GetScholar(ctx context.Context, id uuid.UUID) (*models.Scholar, error) {
	return s.scholarRepo.GetByID(ctx, id)
}

func (s *ScholarService) ListScholars(ctx context.Context, page, pageSize int) ([]*models.Scholar, int, error) {
	return s.scholarRepo.List(ctx, page, pageSize)
}
