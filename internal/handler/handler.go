package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/krishanu7/url-shortener/internal/repository"
	"github.com/krishanu7/url-shortener/internal/validator"
	"github.com/krishanu7/url-shortener/pkg/base62"
)

type ShortenRequest struct {
	URL   string `json:"url"`
	Alias string `json:"alias,omitempty"`
}

type ShortenResponse struct {
	ShortURL string `json:"shortUrl"`
	Error    string `json:"error,omitempty"`
}

type Handler struct {
	repo    repository.Repository
	baseURL string
}

func NewHandler(repo repository.Repository, baseURL string) *Handler {
	// Ensure baseURL doesn't end with a slash for clean concatenation
	baseURL = strings.TrimRight(baseURL, "/")
	return &Handler{
		repo:    repo,
		baseURL: baseURL,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/shorten", h.ShortenURL)
	r.Get("/{code}", h.RedirectURL)
}

func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, ShortenResponse{Error: "invalid request body"})
		return
	}

	if !validator.IsValidURL(req.URL) {
		h.writeJSON(w, http.StatusBadRequest, ShortenResponse{Error: "invalid url provided"})
		return
	}

	ctx := r.Context()

	// If no alias is provided, check if the URL already exists
	if req.Alias == "" {
		existingCode, err := h.repo.FindByURL(ctx, req.URL)
		if err == nil {
			// Found existing URL, return its code
			h.writeJSON(w, http.StatusOK, ShortenResponse{ShortURL: h.baseURL + "/" + existingCode})
			return
		}
		if !errors.Is(err, repository.ErrNotFound) {
			h.writeJSON(w, http.StatusInternalServerError, ShortenResponse{Error: "database error"})
			return
		}
	}

	var shortCode string

	// Determine the short code
	if req.Alias != "" {
		shortCode = req.Alias
		id, err := h.repo.NextID(ctx)
		if err != nil {
			h.writeJSON(w, http.StatusInternalServerError, ShortenResponse{Error: "failed to generate id"})
			return
		}
		err = h.repo.Create(ctx, id, req.URL, shortCode, true)
		if err != nil {
			if errors.Is(err, repository.ErrAlreadyExists) {
				h.writeJSON(w, http.StatusConflict, ShortenResponse{Error: "alias already exists"})
				return
			}
			h.writeJSON(w, http.StatusInternalServerError, ShortenResponse{Error: "database error"})
			return
		}

	} else {
		// Generate short code using Base62
		id, err := h.repo.NextID(ctx)
		if err != nil {
			h.writeJSON(w, http.StatusInternalServerError, ShortenResponse{Error: "failed to generate id"})
			return
		}

		shortCode = base62.Encode(id)
		err = h.repo.Create(ctx, id, req.URL, shortCode, false)
		if err != nil {
			if errors.Is(err, repository.ErrDuplicateAutoURL) {
				// RACE CONDITION CAUGHT! Another goroutine/server successfully inserted it 
				// between our FindByURL and Create calls. Let's fetch their generated code.
				existingCode, findErr := h.repo.FindByURL(ctx, req.URL)
				if findErr == nil {
					h.writeJSON(w, http.StatusOK, ShortenResponse{ShortURL: h.baseURL + "/" + existingCode})
					return
				}
			}
			h.writeJSON(w, http.StatusInternalServerError, ShortenResponse{Error: "database error"})
			return
		}
	}

	h.writeJSON(w, http.StatusOK, ShortenResponse{ShortURL: h.baseURL + "/" + shortCode})
}

func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	url, err := h.repo.FindByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusMovedPermanently)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
