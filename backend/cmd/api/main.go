package main

import (
    "net/http"

    "github.com/go-chi/chi/v5"
    chimiddleware "github.com/go-chi/chi/v5/middleware"
    "github.com/go-chi/cors"
    "github.com/rs/zerolog/log"

    "github.com/sulaiman200/linkvault/backend/internal/cache"
    "github.com/sulaiman200/linkvault/backend/internal/config"
    "github.com/sulaiman200/linkvault/backend/internal/db"
    "github.com/sulaiman200/linkvault/backend/internal/handler"
    "github.com/sulaiman200/linkvault/backend/internal/repository"
    "github.com/sulaiman200/linkvault/backend/internal/service"
)

func main() {
    cfg := config.Load()
    database := db.Connect(cfg.DatabaseURL)
    redisCache := cache.NewRedisCache(cfg.RedisURL)

    // Wire up layers: repository → service → handler
    urlRepo := repository.NewURLRepository(database)
    urlSvc := service.NewURLService(urlRepo, redisCache)
    redirectHandler := handler.NewRedirectHandler(urlSvc)
    urlHandler := handler.NewURLHandler(urlSvc, cfg.BaseURL)

    r := chi.NewRouter()
    r.Use(chimiddleware.Logger)
    r.Use(chimiddleware.Recoverer)
    r.Use(chimiddleware.RequestID)
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins: []string{"http://localhost:5173"},
        AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
        AllowedHeaders: []string{"Authorization", "Content-Type"},
    }))

    // Public redirect route
    r.Get("/{code}", redirectHandler.Redirect)

    // API routes (require auth)
    r.Route("/api/v1", func(r chi.Router) {
        r.Post("/auth/register", urlHandler.Register)
        r.Post("/auth/login", urlHandler.Login)

        r.Group(func(r chi.Router) {
            // r.Use(middleware.RequireAuth(cfg.JWTSecret)) // Add in Phase 2
            r.Post("/links", urlHandler.Shorten)
            r.Get("/links", urlHandler.ListLinks)
            r.Delete("/links/{id}", urlHandler.DeleteLink)
            r.Get("/links/{id}/stats", urlHandler.Stats)
        })
    })

    log.Info().Msgf("LinkVault API listening on :%s", cfg.Port)
    if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
        log.Fatal().Err(err).Msg("Server failed")
    }
}