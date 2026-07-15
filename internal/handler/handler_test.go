package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/krishanu7/url-shortener/internal/cache"
	"github.com/krishanu7/url-shortener/internal/repository"
)

// MockCache implements cache.Cache for testing
type MockCache struct {
	data map[string]string
}

func NewMockCache() *MockCache {
	return &MockCache{data: make(map[string]string)}
}

func (m *MockCache) GetShortCode(ctx context.Context, originalURL string) (string, error) {
	if val, ok := m.data["url:"+originalURL]; ok {
		return val, nil
	}
	return "", cache.ErrCacheMiss
}

func (m *MockCache) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	if val, ok := m.data["code:"+shortCode]; ok {
		return val, nil
	}
	return "", cache.ErrCacheMiss
}

func (m *MockCache) Set(ctx context.Context, shortCode, originalURL string) error {
	m.data["code:"+shortCode] = originalURL
	m.data["url:"+originalURL] = shortCode
	return nil
}

// MockRepository implements repository.Repository for testing
type MockRepository struct {
	nextID      uint64
	urlsByCode  map[string]string // shortCode -> originalURL
	codesByURL  map[string]string // originalURL -> shortCode
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		nextID:     1,
		urlsByCode: make(map[string]string),
		codesByURL: make(map[string]string),
	}
}

func (m *MockRepository) NextID(ctx context.Context) (uint64, error) {
	id := m.nextID
	m.nextID++
	return id, nil
}

func (m *MockRepository) Create(ctx context.Context, id uint64, originalURL, shortCode string, isCustom bool) error {
	if _, exists := m.urlsByCode[shortCode]; exists {
		return repository.ErrAlreadyExists
	}
	m.urlsByCode[shortCode] = originalURL
	if !isCustom {
		m.codesByURL[originalURL] = shortCode
	}
	return nil
}

func (m *MockRepository) FindByCode(ctx context.Context, shortCode string) (string, error) {
	url, exists := m.urlsByCode[shortCode]
	if !exists {
		return "", repository.ErrNotFound
	}
	return url, nil
}

func (m *MockRepository) FindByURL(ctx context.Context, originalURL string) (string, error) {
	code, exists := m.codesByURL[originalURL]
	if !exists {
		return "", repository.ErrNotFound
	}
	return code, nil
}

func TestShortenURL(t *testing.T) {

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedURL    string
	}{
		{
			name: "Valid new URL",
			requestBody: ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusOK,
			expectedURL: "http://localhost:8080/1", // 1 encoded in base62 is "1"
		},
		{
			name: "Duplicate URL returns existing",
			requestBody: ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusOK,
			expectedURL: "http://localhost:8080/1", // Should return the same as above
		},
		{
			name: "Invalid URL format",
			requestBody: ShortenRequest{URL: "not-a-url"},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Custom alias",
			requestBody: ShortenRequest{URL: "https://google.com", Alias: "goog"},
			expectedStatus: http.StatusOK,
			expectedURL: "http://localhost:8080/goog",
		},
		{
			name: "Custom alias conflict",
			requestBody: ShortenRequest{URL: "https://yahoo.com", Alias: "goog"},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize fresh repo and cache for each test to prevent state leakage
			repo := NewMockRepository()
			mockCache := NewMockCache()
			h := NewHandler(repo, mockCache, "http://localhost:8080")
			r := chi.NewRouter()
			h.RegisterRoutes(r)
			
			// Setup conflicting alias if needed
			if tt.name == "Custom alias conflict" {
				repo.Create(context.Background(), 99, "https://old.com", "goog", true)
			}

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var resp ShortenResponse
				json.NewDecoder(w.Body).Decode(&resp)
				if resp.ShortURL != tt.expectedURL {
					t.Errorf("Expected URL %s, got %s", tt.expectedURL, resp.ShortURL)
				}
			}
		})
	}
}

func TestRedirectURL(t *testing.T) {
	repo := NewMockRepository()
	// Pre-seed some data
	repo.Create(context.Background(), 1, "https://example.com", "1", false)
	repo.Create(context.Background(), 2, "https://google.com", "goog", true)

	mockCache := NewMockCache()
	h := NewHandler(repo, mockCache, "http://localhost:8080")
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	tests := []struct {
		name           string
		code           string
		expectedStatus int
		expectedURL    string
	}{
		{
			name: "Existing code",
			code: "1",
			expectedStatus: http.StatusMovedPermanently,
			expectedURL: "https://example.com",
		},
		{
			name: "Existing alias",
			code: "goog",
			expectedStatus: http.StatusMovedPermanently,
			expectedURL: "https://google.com",
		},
		{
			name: "Not found",
			code: "unknown",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/"+tt.code, nil)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusMovedPermanently {
				loc := w.Header().Get("Location")
				if loc != tt.expectedURL {
					t.Errorf("Expected Location %s, got %s", tt.expectedURL, loc)
				}
			}
		})
	}
}
