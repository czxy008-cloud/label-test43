package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"ancient-texts-platform/internal/handlers"
	"ancient-texts-platform/internal/repository"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("警告: 未找到 .env 文件，使用环境变量: %v", err)
	}

	mode := os.Getenv("SERVER_MODE")
	if mode == "" {
		mode = "debug"
	}
	gin.SetMode(mode)

	dbConfig := repository.LoadConfig()
	if err := repository.Connect(dbConfig); err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	defer repository.Close()
	log.Println("数据库连接成功")

	r := gin.Default()

	middleware := handlers.NewMiddleware()
	r.Use(middleware.CORSMiddleware())

	r.MaxMultipartMemory = 10 << 20

	scholarHandler := handlers.NewScholarHandler()
	textHandler := handlers.NewTextHandler()
	annotationHandler := handlers.NewAnnotationHandler()

	api := r.Group("/api/v1")
	{
		public := api.Group("")
		{
			public.POST("/auth/register", scholarHandler.Register)
			public.POST("/auth/login", scholarHandler.Login)

			public.GET("/texts", textHandler.ListTexts)
			public.GET("/texts/search", textHandler.SearchTexts)
			public.GET("/texts/:id", textHandler.GetText)
			public.GET("/texts/:text_id/chapters", textHandler.GetChapters)
			public.GET("/chapters/:id", textHandler.GetChapter)
			public.GET("/chapters/:chapter_id/paragraphs", textHandler.GetParagraphs)

			public.GET("/annotations/:id", annotationHandler.GetAnnotation)
			public.GET("/texts/:text_id/annotations", annotationHandler.GetAnnotationsByText)
			public.GET("/chapters/:chapter_id/annotations", annotationHandler.GetAnnotationsByChapter)
			public.GET("/annotations/:annotation_id/versions", annotationHandler.GetAnnotationVersions)
			public.GET("/annotations/:annotation_id/diff", annotationHandler.GetVersionDiff)

			public.GET("/scholars", scholarHandler.ListScholars)
			public.GET("/scholars/:id", scholarHandler.GetScholar)
		}

		auth := api.Group("")
		auth.Use(middleware.AuthRequired())
		{
			auth.GET("/auth/profile", scholarHandler.GetProfile)

			auth.POST("/texts/upload", textHandler.UploadText)
			auth.DELETE("/texts/:id", textHandler.DeleteText)
			auth.DELETE("/chapters/:id", textHandler.DeleteChapter)

			auth.POST("/annotations", annotationHandler.CreateAnnotation)
			auth.PUT("/annotations", annotationHandler.UpdateAnnotation)
			auth.POST("/annotations/:annotation_id/restore", annotationHandler.RestoreVersion)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "古典文献数字化标注平台运行正常",
			"version": "1.0.0",
		})
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	addr := fmt.Sprintf("%s:%s", host, port)
	log.Printf("服务器启动在 %s", addr)
	log.Printf("模式: %s", mode)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
