package app

import (
    "fmt"

    "nuoying-ai/backend/internal/auth"
    "nuoying-ai/backend/internal/bootstrap"
    "nuoying-ai/backend/internal/config"
    "nuoying-ai/backend/internal/http/router"
    "nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/persistence"
)

func RunHTTPServer() error {
    cfg := config.Load()
    auth.Init(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.AccessTokenTTLSeconds)
    persistence.Init(cfg.Database)
    payment.Init(cfg.Payment, cfg.App.BaseURL)
    bootstrap.Init(cfg)
    engine := router.New(cfg)
    return engine.Run(fmt.Sprintf(":%s", cfg.App.Port))
}
