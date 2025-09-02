package authorcontroller

import (
	"encoding/json"
	"errors"
	"go-native-api/config"
	"go-native-api/helper"
	"go-native-api/src/dto"
	"go-native-api/src/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// Index godoc
// @Summary      Get all authors
// @Description  Get list of all authors
// @Tags         Authors
// @Produce      json
// @Success      200  {array}   dto.AuthorResponse
// @Failure      500  {object}  helper.SwaggerResponse
// @Router       /authors [get]
func Index(w http.ResponseWriter, r *http.Request) {
	var author []models.Author

	if err := config.DB.Find(&author).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	helper.Response(w, http.StatusOK, "Lists of Author", &author)
}

// Find godoc
// @Summary      Get author by ID
// @Description  Find author data by its UUID
// @Tags         Authors
// @Produce      json
// @Param        id   path      string  true  "Author ID"
// @Success      200  {object}  dto.AuthorResponse
// @Failure      400  {object}  helper.SwaggerResponse
// @Failure      404  {object}  helper.SwaggerResponse
// @Router       /authors/{id} [get]
func Find(w http.ResponseWriter, r *http.Request) {
	authorId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(authorId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var author models.Author

	if err := config.DB.First(&author, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Response(w, http.StatusNotFound, "Author Not Found", nil)
			return
		}

		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	helper.Response(w, http.StatusOK, "Author Found", &author)

}

// Store godoc
// @Summary      Create new author
// @Description  Store new author into database
// @Tags         Authors
// @Accept       json
// @Produce      json
// @Param        author  body      dto.AuthorStoreRequest  true  "Author data"
// @Success      201     {object}  dto.AuthorResponse
// @Failure      400     {object}  helper.SwaggerResponse
// @Failure      500     {object}  helper.SwaggerResponse
// @Router       /authors [post]
func Store(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthorStoreRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	defer r.Body.Close()

	// collect data that will inserted
	author := models.Author{
		Name:   req.Name,
		Gender: req.Gender,
		Email:  req.Email,
		Age:    req.Age,
	}

	// execute insert data
	if err := config.DB.Create(&author).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// mapping response after insert
	res := dto.AuthorResponse{
		ID:        author.ID,
		Name:      author.Name,
		Gender:    author.Gender,
		Email:     author.Email,
		Age:       author.Age,
		CreatedAt: *author.CreatedAt,
		UpdatedAt: *author.UpdatedAt,
	}

	helper.Response(w, http.StatusCreated, "New Author created successfully!", &res)
}

// Update godoc
// @Summary      Update author
// @Description  Update existing author by its UUID
// @Tags         Authors
// @Accept       json
// @Produce      json
// @Param        id      path      string                   true  "Author ID"
// @Param        author  body      dto.AuthorUpdateRequest  true  "Updated author data"
// @Success      200     {object}  dto.AuthorResponse
// @Failure      400     {object}  helper.SwaggerResponse
// @Failure      404     {object}  helper.SwaggerResponse
// @Failure      500     {object}  helper.SwaggerResponse
// @Router       /authors/{id} [put]
func Update(w http.ResponseWriter, r *http.Request) {
	authorId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(authorId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var author models.Author

	if err := config.DB.First(&author, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Response(w, http.StatusNotFound, "Author Not Found", nil)
			return
		}

		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	var req dto.AuthorUpdateRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	defer r.Body.Close()

	// hanya update field yang dikirim
	if req.Name != nil {
		author.Name = *req.Name
	}
	if req.Email != nil {
		author.Email = *req.Email
	}
	if req.Gender != nil {
		author.Gender = *req.Gender
	}
	if req.Age != nil {
		author.Age = *req.Age
	}

	// exceute save changes
	if err := config.DB.Save(&author).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// mapping response after update
	res := dto.AuthorResponse{
		ID:        author.ID,
		Name:      author.Name,
		Gender:    author.Gender,
		Email:     author.Email,
		Age:       author.Age,
		CreatedAt: *author.CreatedAt,
		UpdatedAt: *author.UpdatedAt,
	}

	helper.Response(w, http.StatusCreated, "Author updated successfully!", &res)

}

// Destroy godoc
// @Summary      Delete author
// @Description  Delete author by its UUID
// @Tags         Authors
// @Produce      json
// @Param        id   path      string  true  "Author ID"
// @Success      200  {object}  dto.AuthorResponse
// @Failure      400  {object}  helper.SwaggerResponse
// @Failure      404  {object}  helper.SwaggerResponse
// @Failure      500  {object}  helper.SwaggerResponse
// @Router       /authors/{id} [delete]
func Destroy(w http.ResponseWriter, r *http.Request) {
	authorId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(authorId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
	}

	var author models.Author

	if err := config.DB.First(&author, "id = ?", uid).Error; err != nil {
		helper.Response(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	if err := config.DB.Delete(&author).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	res := dto.AuthorResponse{
		ID:        author.ID,
		Name:      author.Name,
		Gender:    author.Gender,
		Email:     author.Email,
		Age:       author.Age,
		CreatedAt: *author.CreatedAt,
		UpdatedAt: *author.UpdatedAt,
	}

	helper.Response(w, http.StatusOK, "Author deleted successfully!", &res)

}
