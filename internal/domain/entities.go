package domain

import (
	"context"
	"mime/multipart"
	"time"

)

// --- ENTITIES ---

// Category: Kategori Hadits (Hanya Nama, Tanpa Gambar)
type Category struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	UUID      string    `gorm:"type:uuid;uniqueIndex" json:"id"`
	Name      string    `gorm:"index" json:"name"` // Nama Kategori
	Hadiths   []Hadith  `gorm:"foreignKey:CategoryID" json:"hadiths,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Hadith: Entitas utama
type Hadith struct {
	ID            uint      `gorm:"primaryKey" json:"-"`
	UUID          string    `gorm:"type:uuid;uniqueIndex" json:"id"`
	Title         string    `gorm:"index" json:"title"`           // Judul Hadits
	Arabic        string    `gorm:"type:text" json:"arabic"`      // Teks Arab
	Latin         string    `gorm:"type:text" json:"latin"`       // Transliterasi Latin
	Translation   string    `gorm:"type:text" json:"translation"` // Terjemahan
	Explanation   string    `gorm:"type:text" json:"explanation"` // Penjelasan
	ImageURL      string    `json:"image_url"`                    // Gambar/Cover Hadits
	DominantColor string    `json:"dominant_color"`
	CategoryID    uint      `gorm:"index" json:"category_id"`
	Category      Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	UserID        string    `gorm:"index" json:"user_id"`
	Status        string    `gorm:"index;default:'Draft'" json:"status"`
	CreatedAt     time.Time `gorm:"index;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// UserChoiceHadith
type UserChoiceHadith struct {
	UserID     string `gorm:"primaryKey" json:"user_id"`
	CategoryID uint   `gorm:"primaryKey" json:"category_id"`
}

// Recommendation
type Recommendation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    string    `gorm:"index" json:"user_id"`
	HadithID  uint      `gorm:"index" json:"hadith_id"`
	Hadith    Hadith    `gorm:"foreignKey:HadithID" json:"hadith"`
	Score     float64   `json:"score"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// --- INTERFACES ---

type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByName(ctx context.Context, name string) (*Category, error)
	GetByUUID(ctx context.Context, uuid string) (*Category, error)
	GetAll(ctx context.Context) ([]Category, error)
	Search(ctx context.Context, query string) ([]Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, uuid string) error
	// UpdateColor dihapus karena tidak ada gambar
}

type HadithRepository interface {
	Create(ctx context.Context, h *Hadith) error
	GetAll(ctx context.Context, page, limit int, sort string) ([]Hadith, error)
	Search(ctx context.Context, query string) ([]Hadith, error)
	GetByID(ctx context.Context, id uint) (*Hadith, error)
	GetByUUID(ctx context.Context, uuid string) (*Hadith, error)
	Update(ctx context.Context, h *Hadith) error
	Delete(ctx context.Context, uuid string) error
	GetRecommendations(ctx context.Context, userID string) ([]Recommendation, error)
	UpdateColor(ctx context.Context, id uint, color string) error
	CheckDuplicate(ctx context.Context, title string) (bool, error)
}

type PreferenceRepository interface {
	SaveHadithChoices(ctx context.Context, choices []UserChoiceHadith) error
	ClearChoices(ctx context.Context, userID string) error
}

type PreferenceUseCase interface {
	SavePreferences(ctx context.Context, userID string, hadithCatIDs []string) error
}

type RedisRepository interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Del(ctx context.Context, key string) error
	DeletePrefix(ctx context.Context, prefix string) error
}

type StorageRepository interface {
	Upload(file multipart.File, header *multipart.FileHeader) (string, error)
	Delete(fileURL string) error
}

type CategoryUseCase interface {
	// Create & Update tidak lagi butuh file/header
	Create(ctx context.Context, name string) (*Category, error)
	GetAll(ctx context.Context) ([]Category, error)
	Get(ctx context.Context, uuid string) (*Category, error)
	Search(ctx context.Context, query string) ([]Category, error)
	Update(ctx context.Context, uuid string, name string) (*Category, error)
	Delete(ctx context.Context, uuid string) error
}

type HadithUseCase interface {
	Create(ctx context.Context, title, arabic, latin, translation, explanation, categoryUUID, userID string, file multipart.File, header *multipart.FileHeader) (*Hadith, error)
	Update(ctx context.Context, uuid, title, arabic, latin, translation, explanation, categoryUUID, status string, file multipart.File, header *multipart.FileHeader) (*Hadith, error)
	GetAll(ctx context.Context, page, limit int, sort string) ([]Hadith, error)
	GetByUUID(ctx context.Context, uuid string) (*Hadith, error)
	Search(ctx context.Context, query string) ([]Hadith, error)
	GetRecommendations(ctx context.Context, userID string) ([]Recommendation, error)
	Delete(ctx context.Context, uuid string) error
}