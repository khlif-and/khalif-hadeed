package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"khalif-hadeed/internal/domain"

)

type CategoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) GetByName(ctx context.Context, name string) (*domain.Category, error) {
	var category domain.Category
	err := r.db.WithContext(ctx).Model(&domain.Category{}).Where("name = ?", name).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepo) GetByUUID(ctx context.Context, uuid string) (*domain.Category, error) {
	var category domain.Category
	err := r.db.WithContext(ctx).Model(&domain.Category{}).Where("uuid = ?", uuid).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepo) Create(ctx context.Context, c *domain.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *CategoryRepo) Update(ctx context.Context, c *domain.Category) error {
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *CategoryRepo) Delete(ctx context.Context, uuid string) error {
	var category domain.Category
	if err := r.db.WithContext(ctx).Select("id").Where("uuid = ?", uuid).First(&category).Error; err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Hapus semua Hadits terkait terlebih dahulu
		if err := tx.Where("category_id = ?", category.ID).Delete(&domain.Hadith{}).Error; err != nil {
			return err
		}
		
		// Hapus Kategori
		return tx.Delete(&category).Error
	})
}

func (r *CategoryRepo) GetAll(ctx context.Context) ([]domain.Category, error) {
	var cats []domain.Category
	err := r.db.WithContext(ctx).Order("id ASC").Find(&cats).Error
	return cats, err
}

func (r *CategoryRepo) Search(ctx context.Context, query string) ([]domain.Category, error) {
	var categories []domain.Category
	pattern := "%" + query + "%"
	err := r.db.WithContext(ctx).Where("name ILIKE ?", pattern).Limit(10).Find(&categories).Error
	return categories, err
}