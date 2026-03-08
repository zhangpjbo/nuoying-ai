package router

import (
	"github.com/gin-gonic/gin"
	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/http/handler"
	"nuoying-ai/backend/internal/middleware"
)

func New(cfg config.Config) *gin.Engine {
	engine := gin.Default()

	registerFrontendRoutes(engine, cfg.Frontend.Dir)

	v1 := engine.Group("/api/v1")
	v1.Use(middleware.OptionalCurrentUser())
	{
		v1.GET("/health", handler.Health)

		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login/code", handler.LoginByCode)
			authGroup.POST("/refresh", handler.RefreshAccessToken)
			authGroup.POST("/logout", handler.Logout)
		}

		userGroup := v1.Group("/users/me")
		{
			userGroup.GET("", handler.CurrentUser)
		}

		v1.GET("/assets", handler.ListAssets)
		v1.POST("/assets/upload-token", handler.CreateUploadToken)
		v1.POST("/assets", handler.RegisterAsset)

		v1.GET("/templates", handler.ListTemplates)

		v1.POST("/generation-jobs", handler.CreateGenerationJob)
		v1.GET("/generation-jobs", handler.ListGenerationJobs)
		v1.GET("/generation-jobs/:id", handler.GetGenerationJob)
		v1.GET("/generation-jobs/:id/attempts", handler.ListGenerationJobAttempts)
		v1.GET("/generation-jobs/:id/events", handler.ListGenerationJobEvents)

		v1.GET("/payment-methods", handler.ListPaymentMethods)
		v1.POST("/orders", handler.CreateOrder)
		v1.GET("/orders/:orderNo", handler.GetOrder)
		v1.POST("/payments/checkout-sessions", handler.CreateCheckoutSession)
		v1.GET("/payments/:paymentNo", handler.GetPaymentSession)
		v1.POST("/payments/webhooks/:provider", handler.HandlePaymentWebhook)
		v1.POST("/payments/:paymentNo/confirm", handler.ConfirmPayment)
		v1.GET("/fulfillments", handler.ListFulfillments)
		v1.POST("/fulfillments/ensure", handler.EnsureFulfillment)
		v1.GET("/fulfillments/:orderNo", handler.GetFulfillment)
		v1.PATCH("/fulfillments/:orderNo", handler.UpdateFulfillment)
		v1.GET("/ops/overview", handler.GetOpsOverview)
		v1.GET("/ops/issues", handler.ListIssues)
		v1.PATCH("/ops/issues/:ticketNo", handler.UpdateIssue)
		v1.GET("/refunds", handler.ListRefunds)
		v1.POST("/refunds", handler.CreateRefund)
		v1.GET("/ops/reconciliation", handler.GetReconciliationOverview)
		v1.GET("/ops/ai-gateway", handler.GetAIGatewayOverview)
		v1.GET("/ops/generation-jobs", handler.ListOpsGenerationJobs)
		v1.GET("/ops/generation-attempts", handler.ListOpsGenerationAttempts)
		v1.GET("/ops/generation-events", handler.ListOpsGenerationEvents)
		v1.GET("/ops/generation-stats", handler.GetOpsGenerationStats)
		v1.GET("/ops/ai-gateway/config", handler.GetAIGatewayConfig)
		v1.PUT("/ops/ai-gateway/config", handler.UpdateAIGatewayConfig)
		v1.POST("/ops/ai-gateway/config/test", handler.TestAIGatewayProvider)
		v1.POST("/ops/ai-gateway/simulate", handler.SimulateAIGateway)
	}

	return engine
}
