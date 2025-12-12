package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"khalif-hadeed/internal/domain"
	"khalif-hadeed/pkg/utils"

)

type PreferenceHandler struct {
	uc domain.PreferenceUseCase
}

func NewPreferenceHandler(uc domain.PreferenceUseCase) *PreferenceHandler {
	return &PreferenceHandler{uc: uc}
}

type SavePreferencesRequest struct {
	HadithCategories []string `json:"hadith_categories"`
}

// SavePreferences godoc
// @Summary      Save user preferences
// @Description  Save preferred hadith categories for the user
// @Tags         preferences
// @Accept       json
// @Produce      json
// @Param        request body SavePreferencesRequest true "Category UUIDs"
// @Success      200  {object}  utils.APIResponse
// @Failure      400  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /preferences [post]
// @Security     BearerAuth
func (h *PreferenceHandler) Save(c *gin.Context) {
	var req SavePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if len(req.HadithCategories) > 5 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Maksimal pilih 5 Kategori Hadits")
		return
	}

	userID := c.GetString("user_id")
	err := h.uc.SavePreferences(c.Request.Context(), userID, req.HadithCategories)
	
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessMessage(c, http.StatusOK, "preferences saved")
}