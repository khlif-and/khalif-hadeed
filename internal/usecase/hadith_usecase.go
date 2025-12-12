package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"time"

	"github.com/google/uuid"

	"khalif-hadeed/internal/config"
	"khalif-hadeed/internal/domain"
	"khalif-hadeed/pkg/utils"

)

type HadithUC struct {
	cfg          *config.Config
	repo         domain.HadithRepository
	categoryRepo domain.CategoryRepository
	redisRepo    domain.RedisRepository
	uploader     *utils.AzureUploader
}

func NewHadithUseCase(cfg *config.Config, repo domain.HadithRepository, categoryRepo domain.CategoryRepository, redisRepo domain.RedisRepository, uploader *utils.AzureUploader) *HadithUC {
	return &HadithUC{
		cfg:          cfg,
		repo:         repo,
		categoryRepo: categoryRepo,
		redisRepo:    redisRepo,
		uploader:     uploader,
	}
}

func (u *HadithUC) Create(ctx context.Context, title, arabic, latin, translation, explanation, categoryUUID, userID string, file multipart.File, header *multipart.FileHeader) (*domain.Hadith, error) {
	// 1. Cek Duplikasi Judul
	if isDup, _ := u.repo.CheckDuplicate(ctx, title); isDup {
		return nil, errors.New("hadith with same title already exists")
	}

	// 2. Validasi Kategori
	cat, err := u.categoryRepo.GetByUUID(ctx, categoryUUID)
	if err != nil || cat == nil {
		return nil, errors.New("invalid category")
	}

	// 3. Inisialisasi Object Hadith
	hadith := &domain.Hadith{
		UUID:        uuid.New().String(),
		Title:       title,
		Arabic:      arabic,
		Latin:       latin,
		Translation: translation,
		Explanation: explanation,
		CategoryID:  cat.ID,
		Category:    *cat,
		UserID:      userID,
		Status:      domain.StatusDraft, // Default Draft
	}

	// 4. Simpan ke Database (Awal)
	if err := u.repo.Create(ctx, hadith); err != nil {
		return nil, err
	}

	// 5. Upload Gambar (Jika ada)
	if file != nil {
		imageURL, domColor, err := utils.UploadAndAnalyzeImage(
			ctx, 
			u.uploader, 
			file, 
			header, 
			u.cfg.AzureContainerHadithName, // Container Khusus Hadith
			u.cfg.HadithImagesPath,         // Path Khusus Hadith
			hadith.UUID,
		)
		
		if err != nil {
			// Rollback: Hapus data di DB jika upload gagal
			u.repo.Delete(ctx, hadith.UUID)
			return nil, err
		}

		hadith.ImageURL = imageURL
		hadith.DominantColor = domColor
		
		// Update record dengan URL gambar
		if err := u.repo.Update(ctx, hadith); err != nil {
			u.uploader.DeleteFromContainer(ctx, u.cfg.AzureContainerHadithName, imageURL)
			u.repo.Delete(ctx, hadith.UUID)
			return nil, err
		}
	}

	// 6. Hapus Cache Redis
	if u.redisRepo != nil {
		_ = u.redisRepo.DeletePrefix(ctx, domain.CacheKeyHadithPrefix)
	}

	return hadith, nil
}

func (u *HadithUC) Update(ctx context.Context, uuid string, title, arabic, latin, translation, explanation, categoryUUID, status string, file multipart.File, header *multipart.FileHeader) (*domain.Hadith, error) {
	hadith, err := u.repo.GetByUUID(ctx, uuid)
	if err != nil || hadith == nil {
		return nil, errors.New("hadith not found")
	}

	oldImageURL := hadith.ImageURL

	// Update Fields jika tidak kosong
	if title != "" { hadith.Title = title }
	if arabic != "" { hadith.Arabic = arabic }
	if latin != "" { hadith.Latin = latin }
	if translation != "" { hadith.Translation = translation }
	if explanation != "" { hadith.Explanation = explanation }
	if status != "" { hadith.Status = status }

	if categoryUUID != "" {
		if cat, _ := u.categoryRepo.GetByUUID(ctx, categoryUUID); cat != nil {
			hadith.CategoryID = cat.ID
			hadith.Category = *cat
		}
	}

	var newImageURL string
	if file != nil {
		// Upload gambar baru
		url, color, err := utils.UploadAndAnalyzeImage(
			ctx, 
			u.uploader, 
			file, 
			header, 
			u.cfg.AzureContainerHadithName, 
			u.cfg.HadithImagesPath, 
			hadith.UUID, // Gunakan UUID lama agar nama file konsisten/menggantikan
		)
		if err != nil {
			return nil, err
		}

		newImageURL = url
		hadith.ImageURL = newImageURL
		hadith.DominantColor = color
	}

	hadith.UpdatedAt = time.Now()

	if err := u.repo.Update(ctx, hadith); err != nil {
		if newImageURL != "" {
			u.uploader.DeleteFromContainer(ctx, u.cfg.AzureContainerHadithName, newImageURL)
		}
		return nil, err
	}

	// Hapus gambar lama jika ada gambar baru
	if newImageURL != "" && oldImageURL != "" {
		u.uploader.DeleteFromContainer(ctx, u.cfg.AzureContainerHadithName, oldImageURL)
	}

	if u.redisRepo != nil {
		_ = u.redisRepo.DeletePrefix(ctx, domain.CacheKeyHadithPrefix)
	}

	return hadith, nil
}

func (u *HadithUC) Delete(ctx context.Context, uuid string) error {
	hadith, err := u.repo.GetByUUID(ctx, uuid)
	if err != nil {
		return err
	}
	if hadith == nil {
		return nil
	}

	if err := u.repo.Delete(ctx, uuid); err != nil {
		return err
	}

	// Hapus gambar dari Azure
	if hadith.ImageURL != "" {
		u.uploader.DeleteFromContainer(ctx, u.cfg.AzureContainerHadithName, hadith.ImageURL)
	}

	if u.redisRepo != nil {
		_ = u.redisRepo.DeletePrefix(ctx, domain.CacheKeyHadithPrefix)
	}

	return nil
}

func (u *HadithUC) GetAll(ctx context.Context, page, limit int, sort string) ([]domain.Hadith, error) {
	// Caching Strategy: key based on query params
	cacheKey := fmt.Sprintf("%sp%d:l%d:s%s", domain.CacheKeyHadithPrefix, page, limit, sort)
	
	if u.redisRepo != nil {
		if cached, _ := u.redisRepo.Get(ctx, cacheKey); cached != "" {
			var hadiths []domain.Hadith
			if json.Unmarshal([]byte(cached), &hadiths) == nil {
				return hadiths, nil
			}
		}
	}

	hadiths, err := u.repo.GetAll(ctx, page, limit, sort)
	if err == nil && u.redisRepo != nil {
		if data, err := json.Marshal(hadiths); err == nil {
			u.redisRepo.Set(ctx, cacheKey, data, 5*time.Minute)
		}
	}
	return hadiths, err
}

func (u *HadithUC) GetByUUID(ctx context.Context, uuid string) (*domain.Hadith, error) {
	hadith, err := u.repo.GetByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	if hadith == nil {
		return nil, domain.ErrNotFound
	}
	return hadith, nil
}

func (u *HadithUC) Search(ctx context.Context, query string) ([]domain.Hadith, error) {
	return u.repo.Search(ctx, query)
}

func (u *HadithUC) GetRecommendations(ctx context.Context, userID string) ([]domain.Recommendation, error) {
	return u.repo.GetRecommendations(ctx, userID)
}