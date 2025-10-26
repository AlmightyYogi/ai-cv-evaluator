package main

import (
	"ai-cv-evaluator/internal/config"
	"ai-cv-evaluator/internal/controllers"
	"ai-cv-evaluator/internal/repositories"
	"ai-cv-evaluator/internal/services"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ No .env file found")
	}
	cfg := config.NewConfig()

	// Init DB
	pgRepo, err := repositories.NewPostgresRepo(cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pgRepo.Close()

	// Init Chroma
	chromaRepo := repositories.NewChromaRepo(cfg.ChromaURL)

	// Init LLM with new constructor
	llmService := services.NewLLMService(cfg)

	// Services
	ragService := services.NewRAGService(chromaRepo, llmService)
	evalService := services.NewEvaluationService(pgRepo, ragService, llmService)

	// Controllers
	uploadCtrl := controllers.NewUploadController(pgRepo)
	evalCtrl := controllers.NewEvaluationController(evalService, pgRepo)

	// Gin Router
	r := gin.Default()
	r.Static("/static", "./frontend")
	r.GET("/", func(c *gin.Context) { c.File("./frontend/index.html") })
	r.POST("/upload", uploadCtrl.Upload)
	r.POST("/evaluate", evalCtrl.Evaluate)
	r.GET("/result/:id", evalCtrl.GetResult)

	// Run server
	go func() {
		if err := r.Run(":8080"); err != nil {
			log.Fatal(err)
		}
	}()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("🛑 Shutting down gracefully...")
	pgRepo.Close()
}