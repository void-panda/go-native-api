package bookcontroller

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
// @Summary      Get all books
// @Description  Retrieve list of all books with their authors
// @Tags         Books
// @Produce      json
// @Success      200 {object} helper.SwaggerResponse{data=[]models.Book}
// @Failure      500 {object} helper.SwaggerResponse
// @Router       /books [get]
func Index(w http.ResponseWriter, r *http.Request) {
	var books []models.Book

	if err := config.DB.Preload("Author").Find(&books).Joins("Author").Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	helper.Response(w, http.StatusOK, "Lists of Book", &books)
}

// Store godoc
// @Summary      Create a new book
// @Description  Create a new book with title, description, and author ID
// @Tags         Books
// @Accept       json
// @Produce      json
// @Param        request body dto.BookStoreRequest true "Book create payload"
// @Success      201 {object} helper.SwaggerResponse{data=dto.BookResponse}
// @Failure      400 {object} helper.SwaggerResponse
// @Failure      404 {object} helper.SwaggerResponse
// @Failure      500 {object} helper.SwaggerResponse
// @Router       /books [post]
func Store(w http.ResponseWriter, r *http.Request) {
	var req dto.BookStoreRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	defer r.Body.Close()

	// Pastikan id author yang diinput ada di DB
	if err := config.DB.First(&models.Author{}, "id = ?", req.AuthorID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Response(w, http.StatusNotFound, err.Error()+": author", nil)
			return
		}

		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// collect data that will inserted
	book := models.Book{
		Title:       req.Title,
		Description: req.Description,
		AuthorID:    req.AuthorID,
	}

	// create book
	if err := config.DB.Preload("Author").Create(&book).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// mapping response DB ke DTO
	res := dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Description: book.Description,
		AuthorID:    book.AuthorID,
		CreatedAt:   *book.CreatedAt,
		UpdatedAt:   *book.UpdatedAt,
	}

	helper.Response(w, http.StatusCreated, "New Book created successfully!", &res)
}

// Find godoc
// @Summary      Get book by ID
// @Description  Retrieve a single book detail by its ID
// @Tags         Books
// @Produce      json
// @Param        id path string true "Book ID"
// @Success      200 {object} helper.SwaggerResponse{data=models.Book}
// @Failure      400 {object} helper.SwaggerResponse
// @Failure      404 {object} helper.SwaggerResponse
// @Failure      500 {object} helper.SwaggerResponse
// @Router       /books/{id} [get]
func Find(w http.ResponseWriter, r *http.Request) {
	bookId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(bookId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var book models.Book

	if err := config.DB.Preload("Author").First(&book, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Response(w, http.StatusNotFound, err.Error(), nil)
			return
		}

		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	helper.Response(w, http.StatusOK, "Book Found!", &book)

}

// Update godoc
// @Summary      Update book by ID
// @Description  Update book details by its ID (partial update allowed)
// @Tags         Books
// @Accept       json
// @Produce      json
// @Param        id path string true "Book ID"
// @Param        request body dto.BookUpdateRequest true "Book update payload"
// @Success      200 {object} helper.SwaggerResponse{data=dto.BookResponse}
// @Failure      400 {object} helper.SwaggerResponse
// @Failure      404 {object} helper.SwaggerResponse
// @Failure      500 {object} helper.SwaggerResponse
// @Router       /books/{id} [put]
func Update(w http.ResponseWriter, r *http.Request) {
	bookId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(bookId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var book models.Book
	if err := config.DB.First(&book, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Response(w, http.StatusNotFound, err.Error(), nil)
			return
		}

		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	var req dto.BookUpdateRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	defer r.Body.Close()

	// hanya update field yang dikirim
	if req.Title != nil {
		book.Title = *req.Title
	}
	if req.Description != nil {
		book.Description = *req.Description
	}
	if req.AuthorID != nil {
		book.AuthorID = *req.AuthorID
	}

	// exceute save changes
	if err := config.DB.Save(&book).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// mapping response after update
	res := dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Description: book.Description,
		AuthorID:    book.AuthorID,
		CreatedAt:   *book.CreatedAt,
		UpdatedAt:   *book.UpdatedAt,
	}

	helper.Response(w, http.StatusOK, "Book Updated Successfully!", &res)

}

// Destroy godoc
// @Summary      Delete book by ID
// @Description  Delete a book permanently by its ID
// @Tags         Books
// @Produce      json
// @Param        id path string true "Book ID"
// @Success      200 {object} helper.SwaggerResponse{data=dto.BookResponse}
// @Failure      400 {object} helper.SwaggerResponse
// @Failure      404 {object} helper.SwaggerResponse
// @Failure      500 {object} helper.SwaggerResponse
// @Router       /books/{id} [delete]
func Destroy(w http.ResponseWriter, r *http.Request) {
	bookId := mux.Vars(r)["id"]
	uid, err := uuid.Parse(bookId)
	if err != nil {
		helper.Response(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var book models.Book
	if err := config.DB.First(&book, uid).Error; err != nil {
		helper.Response(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	if err := config.DB.Delete(&book).Error; err != nil {
		helper.Response(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	res := dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Description: book.Description,
		AuthorID:    book.AuthorID,
		CreatedAt:   *book.CreatedAt,
		UpdatedAt:   *book.UpdatedAt,
	}

	helper.Response(w, http.StatusOK, "Book Deleted Successfully!", &res)
}
