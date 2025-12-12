package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"khalif-hadeed/internal/domain"
	"khalif-hadeed/pkg/utils"

)

type HadithHandler struct {
	uc domain.HadithUseCase
}

func NewHadithHandler(uc domain.HadithUseCase) *HadithHandler {
	return &HadithHandler{uc: uc}
}

// --- DTOs ---

type CreateHadithRequest struct {
	Title       string `form:"title" binding:"required"`
	Arabic      string `form:"arabic" binding:"required"`
	Latin       string `form:"latin" binding:"required"`
	Translation string `form:"translation" binding:"required"`
	Explanation string `form:"explanation" binding:"required"`
	CategoryID  string `form:"category_id" binding:"required"`
}

type UpdateHadithRequest struct {
	Title       string `form:"title"`
	Arabic      string `form:"arabic"`
	Latin       string `form:"latin"`
	Translation string `form:"translation"`
	Explanation string `form:"explanation"`
	CategoryID  string `form:"category_id"`
	Status      string `form:"status"`
}

// --- HANDLERS ---

// CreateHadith godoc
// @Summary      Create a new hadith
// @Description  Create a new hadith with image
// @Tags         hadiths
// @Accept       multipart/form-data
// @Produce      json
// @Param        title        formData  string  true  "Title (e.g., HR. Bukhari)"
// @Param        arabic       formData  string  true  "Arabic Text"
// @Param        latin        formData  string  true  "Latin Text"
// @Param        translation  formData  string  true  "Translation"
// @Param        explanation  formData  string  true  "Explanation/Kandungan"
// @Param        category_id  formData  string  true  "Category UUID"
// @Param        file         formData  file    true  "Hadith Image/Cover"
// @Success      201  {object}  domain.Hadith
// @Failure      400  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /admin/hadiths [post]
// @Security     BearerAuth
func (h *HadithHandler) Create(c *gin.Context) {
	var req CreateHadithRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "hadith image is required")
		return
	}

	userID := c.GetString("user_id")
	
	hadith, err := h.uc.Create(
		c.Request.Context(), 
		req.Title, 
		req.Arabic, 
		req.Latin, 
		req.Translation, 
		req.Explanation, 
		req.CategoryID, 
		userID, 
		file, 
		header,
	)
	
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, hadith)
}

// UpdateHadith godoc
// @Summary      Update a hadith
// @Description  Update hadith details
// @Tags         hadiths
// @Accept       multipart/form-data
// @Produce      json
// @Param        uuid         path      string  true  "Hadith UUID"
// @Param        title        formData  string  false "Title"
// @Param        arabic       formData  string  false "Arabic Text"
// @Param        latin        formData  string  false "Latin Text"
// @Param        translation  formData  string  false "Translation"
// @Param        explanation  formData  string  false "Explanation"
// @Param        category_id  formData  string  false "Category UUID"
// @Param        status       formData  string  false "Status"
// @Param        file         formData  file    false "Hadith Image/Cover"
// @Success      200  {object}  domain.Hadith
// @Failure      500  {object}  utils.APIResponse
// @Router       /admin/hadiths/{uuid} [put]
// @Security     BearerAuth
func (h *HadithHandler) Update(c *gin.Context) {
	var req UpdateHadithRequest
	_ = c.ShouldBind(&req)

	uuid := c.Param("uuid")
	file, header, _ := c.Request.FormFile("file")

	hadith, err := h.uc.Update(
		c.Request.Context(), 
		uuid, 
		req.Title, 
		req.Arabic, 
		req.Latin, 
		req.Translation, 
		req.Explanation, 
		req.CategoryID, 
		req.Status, 
		file, 
		header,
	)
	
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, hadith)
}

// GetAllHadiths godoc
// @Summary      Get all hadiths
// @Description  Get hadiths with pagination
// @Tags         hadiths
// @Produce      json
// @Param        page   query     int     false "Page"
// @Param        limit  query     int     false "Limit"
// @Param        sort   query     string  false "Sort (e.g., created_at desc)"
// @Success      200  {array}   domain.Hadith
// @Failure      500  {object}  utils.APIResponse
// @Router       /hadiths [get]
func (h *HadithHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	sort := c.DefaultQuery("sort", "created_at desc")

	hadiths, err := h.uc.GetAll(c.Request.Context(), page, limit, sort)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, hadiths)
}

// GetHadith godoc
// @Summary      Get hadith by UUID
// @Description  Retrieve a single hadith
// @Tags         hadiths
// @Produce      json
// @Param        uuid   path      string  true  "Hadith UUID"
// @Success      200  {object}  domain.Hadith
// @Failure      404  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /hadiths/{uuid} [get]
func (h *HadithHandler) GetOne(c *gin.Context) {
	uuid := c.Param("uuid")
	hadith, err := h.uc.GetByUUID(c.Request.Context(), uuid)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "hadith not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, hadith)
}

// SearchHadiths godoc
// @Summary      Search hadiths
// @Description  Search hadiths by title, translation, or content
// @Tags         hadiths
// @Produce      json
// @Param        q    query     string  true  "Search Query"
// @Success      200  {array}   domain.Hadith
// @Failure      500  {object}  utils.APIResponse
// @Router       /search/hadiths [get]
func (h *HadithHandler) Search(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "query required")
		return
	}
	hadiths, err := h.uc.Search(c.Request.Context(), q)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, hadiths)
}

// DeleteHadith godoc
// @Summary      Delete a hadith
// @Description  Delete a hadith by UUID
// @Tags         hadiths
// @Produce      json
// @Param        uuid path      string  true  "Hadith UUID"
// @Success      200  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /admin/hadiths/{uuid} [delete]
// @Security     BearerAuth
func (h *HadithHandler) Delete(c *gin.Context) {
	uuid := c.Param("uuid")
	if err := h.uc.Delete(c.Request.Context(), uuid); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessMessage(c, http.StatusOK, "hadith deleted successfully")
}

// GetRecommendations godoc
// @Summary      Get hadith recommendations
// @Description  Get recommended hadiths based on user preference
// @Tags         hadiths
// @Produce      json
// @Success      200  {array}   domain.Recommendation
// @Failure      500  {object}  utils.APIResponse
// @Router       /hadiths/recommendations [get]
// @Security     BearerAuth
func (h *HadithHandler) GetRecommendations(c *gin.Context) {
    userID := c.GetString("user_id")
    
    recs, err := h.uc.GetRecommendations(c.Request.Context(), userID)
    
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
        return
    }
    utils.SuccessResponse(c, http.StatusOK, recs)
}