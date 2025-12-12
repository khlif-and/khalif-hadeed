//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"khalif-hadeed/internal/config"
	"khalif-hadeed/internal/domain"
	"khalif-hadeed/internal/handler"
	"khalif-hadeed/internal/repository"
	"khalif-hadeed/internal/usecase"

)

func InitializeApp() (*App, error) {
	wire.Build(
		config.LoadConfig,
		ProvideDB,
		ProvideRedis,
		ProvideAzureUploader, // Tetap ada karena dipakai oleh HadithUC

		// Repositories
		repository.NewCategoryRepository,
		repository.NewHadithRepository,
		repository.NewCacheRepository,
		repository.NewPreferenceRepository,

		// Bindings Repository Interfaces
		wire.Bind(new(domain.CategoryRepository), new(*repository.CategoryRepo)),
		wire.Bind(new(domain.HadithRepository), new(*repository.HadithRepo)),
		wire.Bind(new(domain.RedisRepository), new(*repository.RedisRepo)),
		wire.Bind(new(domain.PreferenceRepository), new(*repository.PreferenceRepo)),

		// Usecases
		// Wire otomatis tahu NewCategoryUseCase sekarang hanya butuh (repo, redis)
		usecase.NewCategoryUseCase, 
		usecase.NewHadithUseCase,
		usecase.NewPreferenceUseCase,

		// Bindings Usecase Interfaces
		wire.Bind(new(domain.CategoryUseCase), new(*usecase.CategoryUC)),
		wire.Bind(new(domain.HadithUseCase), new(*usecase.HadithUC)),
		wire.Bind(new(domain.PreferenceUseCase), new(*usecase.PreferenceUC)),

		// Handlers
		handler.NewCategoryHandler,
		handler.NewHadithHandler,
		handler.NewPreferenceHandler,

		// App Initialization
		NewApp,
	)
	return &App{}, nil
}