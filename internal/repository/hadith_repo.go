package repository

import (
	"context"

	"gorm.io/gorm"

	"khalif-hadeed/internal/domain"

)

type HadithRepo struct {
	db *gorm.DB
}

func NewHadithRepository(db *gorm.DB) *HadithRepo {
	return &HadithRepo{db: db}
}

func (r *HadithRepo) Create(ctx context.Context, h *domain.Hadith) error {
	return r.db.WithContext(ctx).Create(h).Error
}

// CheckDuplicate mengecek apakah judul hadits sudah ada
func (r *HadithRepo) CheckDuplicate(ctx context.Context, title string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Hadith{}).
		Where("title = ?", title).
		Count(&count).Error

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *HadithRepo) GetAll(ctx context.Context, page, limit int, sort string) ([]domain.Hadith, error) {
	var hadiths []domain.Hadith
	offset := (page - 1) * limit
	err := r.db.WithContext(ctx).Preload("Category").
		Order(sort).Limit(limit).Offset(offset).Find(&hadiths).Error
	return hadiths, err
}

// Search mencari hadits berdasarkan judul, terjemahan, atau penjelasan
func (r *HadithRepo) Search(ctx context.Context, query string) ([]domain.Hadith, error) {
	var hadiths []domain.Hadith
	pattern := "%" + query + "%"
	
	// Mencari di Title, Translation, atau Explanation
	err := r.db.WithContext(ctx).Preload("Category").
		Where("title ILIKE ? OR translation ILIKE ? OR explanation ILIKE ?", pattern, pattern, pattern).
		Limit(20).Find(&hadiths).Error
		
	return hadiths, err
}

func (r *HadithRepo) GetByID(ctx context.Context, id uint) (*domain.Hadith, error) {
	var hadith domain.Hadith
	err := r.db.WithContext(ctx).Preload("Category").First(&hadith, id).Error
	return &hadith, err
}

func (r *HadithRepo) GetByUUID(ctx context.Context, uuid string) (*domain.Hadith, error) {
	var hadith domain.Hadith
	err := r.db.WithContext(ctx).
		Preload("Category").
		Where("uuid = ?", uuid).
		First(&hadith).Error
	
	return &hadith, err
}

func (r *HadithRepo) Update(ctx context.Context, h *domain.Hadith) error {
	return r.db.WithContext(ctx).Save(h).Error
}

func (r *HadithRepo) UpdateColor(ctx context.Context, id uint, color string) error {
	return r.db.WithContext(ctx).Model(&domain.Hadith{}).Where("id = ?", id).Update("dominant_color", color).Error
}

func (r *HadithRepo) Delete(ctx context.Context, uuid string) error {
	var hadith domain.Hadith
	if err := r.db.WithContext(ctx).Select("id").Where("uuid = ?", uuid).First(&hadith).Error; err != nil {
		return err
	}
	
	// Hapus Hadith (Recommendation terkait biasanya di-handle via foreign key cascade atau soft delete)
	return r.db.WithContext(ctx).Delete(&hadith).Error
}

func (r *HadithRepo) GetRecommendations(ctx context.Context, userID string) ([]domain.Recommendation, error) {
	var recs []domain.Recommendation

	// Menggunakan Preload untuk memuat data Hadith dan Category terkait
	err := r.db.WithContext(ctx).
		Preload("Hadith").
		Preload("Hadith.Category").
		Where("user_id = ?", userID).
		Order("score DESC").
		Limit(10).
		Find(&recs).Error

	return recs, err
}