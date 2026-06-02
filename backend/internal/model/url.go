package model

import (
    "time"
    "github.com/google/uuid"
)

type URL struct {
    ID          uuid.UUID  `db:"id"           json:"id"`
    UserID      uuid.UUID  `db:"user_id"       json:"user_id"`
    ShortCode   string     `db:"short_code"    json:"short_code"`
    OriginalURL string     `db:"original_url"  json:"original_url"`
    Title       string     `db:"title"         json:"title"`
    ClickCount  int64      `db:"click_count"   json:"click_count"`
    ExpiresAt   *time.Time `db:"expires_at"    json:"expires_at,omitempty"`
    CreatedAt   time.Time  `db:"created_at"    json:"created_at"`
}

// ShortenRequest is the payload a client POSTs to create a short link
type ShortenRequest struct {
    OriginalURL string `json:"original_url" validate:"required,url"`
    Title       string `json:"title"`
    ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}