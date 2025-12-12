package main

import (
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "khalif-hadeed/docs" // Pastikan docs di-generate ulang dengan swaggo
	"khalif-hadeed/internal/config"
	"khalif-hadeed/pkg/middleware"

)

func SetupRoutes(r *gin.Engine, app *App, cfg *config.Config) {
	r.Use(middleware.Logger())
	
	// Swagger Documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	// Global Rate Limiter
	limiter := middleware.RateLimitConfig{Limit: 300, Window: time.Minute}
	r.Use(middleware.RateLimit(app.RDB, limiter))
	
	auth := middleware.AuthMiddleware(cfg.JWTSecret)
	admin := middleware.OnlyAdmin()

	// --- PUBLIC ROUTES ---
	
	// Categories
	r.GET("/api/categories", app.CategoryHandler.GetAll)
	r.GET("/api/categories/:id", app.CategoryHandler.GetOne)
	r.GET("/api/search/categories", app.CategoryHandler.Search)
	
	// Hadiths
	r.GET("/api/hadiths", app.HadithHandler.GetAll)
	r.GET("/api/hadiths/:uuid", app.HadithHandler.GetOne)
	r.GET("/api/search/hadiths", app.HadithHandler.Search)

	// --- PROTECTED USER ROUTES ---
	protected := r.Group("/api")
	protected.Use(auth)
	{
		// Mendapatkan rekomendasi hadits berdasarkan preferensi
		protected.GET("/hadiths/recommendations", app.HadithHandler.GetRecommendations)
		
		// Menyimpan preferensi kategori hadits user
		protected.POST("/preferences", app.PreferenceHandler.Save)
	}

	// --- ADMIN ROUTES ---
	adm := r.Group("/api/admin")
	adm.Use(auth, admin)
	{
		// Manage Categories
		adm.POST("/categories", app.CategoryHandler.Create)
		adm.PUT("/categories/:id", app.CategoryHandler.Update)
		adm.DELETE("/categories/:id", app.CategoryHandler.Delete)
		
		// Manage Hadiths
		adm.POST("/hadiths", app.HadithHandler.Create)
		adm.PUT("/hadiths/:uuid", app.HadithHandler.Update)
		adm.DELETE("/hadiths/:uuid", app.HadithHandler.Delete)
	}
}