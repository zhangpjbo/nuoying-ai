package middleware

import (
    "strings"

    "github.com/gin-gonic/gin"
    "nuoying-ai/backend/internal/auth"
)

func OptionalCurrentUser() gin.HandlerFunc {
    return func(ctx *gin.Context) {
        bearerToken := auth.ExtractBearerToken(ctx.GetHeader("Authorization"))
        if bearerToken != "" {
            if user, err := auth.ParseAccessToken(bearerToken); err == nil {
                auth.WithCurrentUser(ctx, user)
                ctx.Next()
                return
            }
        }

        userID := auth.ParseDemoUserID(ctx.GetHeader("X-Demo-User-Id"))
        target := strings.TrimSpace(ctx.GetHeader("X-Demo-User-Target"))
        role := strings.TrimSpace(ctx.GetHeader("X-Demo-Role"))
        if target == "" {
            target = strings.TrimSpace(ctx.Query("demo_user_target"))
        }
        auth.WithCurrentUser(ctx, auth.ResolveCurrentUserWithRole(userID, target, role))
        ctx.Next()
    }
}
