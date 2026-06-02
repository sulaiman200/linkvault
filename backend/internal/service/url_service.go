package service

import (
    "context"
    "crypto/rand"
    "encoding/base64"
    "fmt"
    "time"

    "github.com/sulaiman200/linkvault/backend/internal/cache"
    "github.com/sulaiman200/linkvault/backend/internal/model"
    "github.com/sulaiman200/linkvault/backend/internal/repository"
    "github.com/google/uuid"
)

type URLService struct {
    repo  *repository.URLRepository
    cache *cache.RedisCache
}

func NewURLService(repo *repository.URLRepository, c *cache.RedisCache) *URLService {
    return &URLService{repo: repo, cache: c}
}

// Shorten creates a new short link and caches the mapping immediately.
func (s *URLService) Shorten(ctx context.Context, userID uuid.UUID, req model.ShortenRequest) (*model.URL, error) {
    code, err := generateCode(6)
    if err != nil {
        return nil, fmt.Errorf("generating short code: %w", err)
    }

    u := &model.URL{
        ID:          uuid.New(),
        UserID:      userID,
        ShortCode:   code,
        OriginalURL: req.OriginalURL,
        Title:       req.Title,
        ExpiresAt:   req.ExpiresAt,
        CreatedAt:   time.Now(),
    }

    if err := s.repo.Create(ctx, u); err != nil {
        return nil, fmt.Errorf("saving url: %w", err)
    }

    // Warm the cache immediately so the first redirect is fast
    s.cache.Set(ctx, code, req.OriginalURL, 24*time.Hour)

    return u, nil
}

// Resolve returns the original URL for a short code.
// Cache-first: hits Redis, falls back to Postgres, re-warms cache on miss.
func (s *URLService) Resolve(ctx context.Context, code string) (string, error) {
    // 1. Try Redis cache
    if original, err := s.cache.Get(ctx, code); err == nil {
        return original, nil
    }

    // 2. Cache miss — hit the database
    u, err := s.repo.FindByShortCode(ctx, code)
    if err != nil {
        return "", fmt.Errorf("url not found: %w", err)
    }

    // 3. Check expiry
    if u.ExpiresAt != nil && u.ExpiresAt.Before(time.Now()) {
        return "", fmt.Errorf("url expired")
    }

    // 4. Re-warm cache
    s.cache.Set(ctx, code, u.OriginalURL, 24*time.Hour)
    return u.OriginalURL, nil
}

func generateCode(n int) (string, error) {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(b)[:n], nil
}