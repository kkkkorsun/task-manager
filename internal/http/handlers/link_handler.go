package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-url-shortener/internal/http/response"
	"go-url-shortener/internal/repository"
	"go-url-shortener/internal/service"

	"github.com/go-chi/chi/v5"
)

type LinkHandler struct {
	linkService *service.LinkService
}

type createLinkRequest struct {
	URL string `json:"url"`
}

func NewLinkHandler(linkService *service.LinkService) *LinkHandler {
	return &LinkHandler{linkService: linkService}
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request createLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	link, err := h.linkService.Create(r.Context(), service.CreateLinkInput{
		OriginalURL: request.URL,
	})
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			response.WriteError(w, http.StatusBadRequest, "invalid url")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.WriteJSON(w, http.StatusCreated, link)
}

func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	link, err := h.linkService.GetByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.WriteError(w, http.StatusNotFound, "link not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

func (h *LinkHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	link, err := h.linkService.GetByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.WriteError(w, http.StatusNotFound, "link not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.WriteJSON(w, http.StatusOK, link)
}
