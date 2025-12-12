package usecase

import (
	"context"

	"khalif-hadeed/internal/domain"

)

type PreferenceUC struct {
	repo    domain.PreferenceRepository
	catRepo domain.CategoryRepository
}

func NewPreferenceUseCase(repo domain.PreferenceRepository, catRepo domain.CategoryRepository) *PreferenceUC {
	return &PreferenceUC{repo: repo, catRepo: catRepo}
}

func (u *PreferenceUC) SavePreferences(ctx context.Context, userID string, hadithCatIDs []string) error {
	// 1. Hapus preferensi lama
	if err := u.repo.ClearChoices(ctx, userID); err != nil {
		return err
	}

	// 2. Siapkan data baru
	var hadithChoices []domain.UserChoiceHadith
	for _, uuid := range hadithCatIDs {
		if cat, _ := u.catRepo.GetByUUID(ctx, uuid); cat != nil {
			hadithChoices = append(hadithChoices, domain.UserChoiceHadith{
				UserID:     userID, 
				CategoryID: cat.ID,
			})
		}
	}

	// 3. Simpan
	return u.repo.SaveHadithChoices(ctx, hadithChoices)
}