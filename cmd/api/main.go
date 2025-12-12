package main

import (
	"flag"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"khalif-hadeed/internal/config"
	"khalif-hadeed/internal/domain"
	"khalif-hadeed/internal/handler"
	"khalif-hadeed/pkg/database"
	"khalif-hadeed/pkg/logger"

)

// @title           Khalif Hadeed API
// @version         1.0
// @description     API Service for Khalif Hadeed Application (Hadith Collection)
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.email   support@khalifhadeed.com

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
type App struct {
	DB                *gorm.DB
	RDB               *redis.Client
	CategoryHandler   *handler.CategoryHandler
	HadithHandler     *handler.HadithHandler     // Menggantikan StoryHandler
	PreferenceHandler *handler.PreferenceHandler
	// ChapterHandler dihapus karena struktur Hadits lebih sederhana
}

// NewApp diperbarui untuk menerima HadithHandler
func NewApp(db *gorm.DB, rdb *redis.Client, ch *handler.CategoryHandler, hh *handler.HadithHandler, ph *handler.PreferenceHandler) *App {
	return &App{
		DB:                db,
		RDB:               rdb,
		CategoryHandler:   ch,
		HadithHandler:     hh,
		PreferenceHandler: ph,
	}
}

func main() {
	logger.Init()

	refreshFlag := flag.Bool("refresh", false, "Reset Database")
	flag.Parse()

	cfg := config.LoadConfig()
	app, err := InitializeApp()
	if err != nil {
		logger.Fatal("Failed to initialize app", zap.Error(err))
	}

	if *refreshFlag {
		database.ResetSchema(app.DB)
		logger.Info("Database reset successfully")
	}

	// Menambahkan tabel entitas baru ke AutoMigrate
	// Menghapus Story, Chapter, Slide, dll.
	app.DB.AutoMigrate(
		&domain.Category{},
		&domain.Hadith{},           // Utama
		&domain.Recommendation{},   // Fitur Rekomendasi
		&domain.UserChoiceHadith{}, // Preferensi User
	)

	database.RunMigrations(app.DB)

	// Seed Categories bisa tetap digunakan jika logic-nya masih relevan (nama kategori hadits)
	database.SeedCategories(app.DB)

	r := gin.New()
	r.Use(gin.Recovery())

	SetupRoutes(r, app, cfg)

	logger.Info("Server starting", zap.String("port", cfg.Port))
	if err := r.Run(":" + cfg.Port); err != nil {
		logger.Fatal("Server start failed", zap.Error(err))
	}
}