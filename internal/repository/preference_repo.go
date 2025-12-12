package repository

import (
	"context"

	"gorm.io/gorm"

	"khalif-hadeed/internal/domain"

)

type PreferenceRepo struct {
	db *gorm.DB
}

func NewPreferenceRepository(db *gorm.DB) *PreferenceRepo {
	return &PreferenceRepo{db: db}
}

func (r *PreferenceRepo) ClearChoices(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.UserChoiceHadith{}).Error
}

func (r *PreferenceRepo) SaveHadithChoices(ctx context.Context, choices []domain.UserChoiceHadith) error {
	if len(choices) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&choices).Error
}