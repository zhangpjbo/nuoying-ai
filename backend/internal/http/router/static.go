package router

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func registerFrontendRoutes(engine *gin.Engine, configuredDir string) {
	frontendDir, ok := resolveFrontendDir(configuredDir)
	if !ok {
		return
	}

	engine.Static("/assets", filepath.Join(frontendDir, "assets"))

	pages := []string{
		"index.html",
		"upload.html",
		"templates.html",
		"studio.html",
		"pricing.html",
		"account.html",
		"payment-success.html",
		"payment-failed.html",
		"payment-processing.html",
		"order-detail.html",
		"payment-attempts.html",
		"fulfillment.html",
		"admin-console.html",
		"ai-provider-config.html",
		"reconciliation.html",
	}

	engine.GET("/", func(ctx *gin.Context) {
		ctx.File(filepath.Join(frontendDir, "index.html"))
	})

	for _, page := range pages {
		page := page
		engine.GET("/"+page, func(ctx *gin.Context) {
			ctx.File(filepath.Join(frontendDir, page))
		})
	}

	engine.GET("/mock-checkout/:provider/:orderNo", func(ctx *gin.Context) {
		provider := ctx.Param("provider")
		orderNo := ctx.Param("orderNo")
		mode := ctx.DefaultQuery("mode", "mock")
		ctx.Header("Content-Type", "text/html; charset=utf-8")
		ctx.String(http.StatusOK, fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Mock Checkout</title>
  <style>
    body { font-family: Inter, Arial, sans-serif; background:#f8fafc; margin:0; color:#0f172a; }
    .wrap { max-width:680px; margin:48px auto; background:#fff; border:1px solid #e2e8f0; border-radius:20px; padding:28px; box-shadow:0 18px 50px rgba(15,23,42,.08); }
    h1 { margin:0 0 12px; font-size:28px; }
    p { line-height:1.8; color:#475569; }
    .tag { display:inline-flex; padding:6px 10px; border-radius:999px; background:rgba(124,58,237,.08); color:#7c3aed; font-size:12px; font-weight:700; }
    .code { margin-top:16px; padding:14px; border-radius:14px; background:#f8fafc; border:1px solid #e2e8f0; }
    a { display:inline-block; margin-top:18px; text-decoration:none; color:#fff; background:#7c3aed; padding:12px 16px; border-radius:12px; }
  </style>
</head>
<body>
  <div class="wrap">
    <span class="tag">Mock Checkout</span>
    <h1>%s 收银台演示页</h1>
    <p>这是为了本地开发准备的模拟收银台地址。正式环境里，这里通常会跳转到 Stripe Hosted Checkout、PayPal Checkout、微信支付中间页或支付宝收银台。</p>
    <div class="code">订单号：%s</div>
    <div class="code">Provider 模式：%s</div>
    <a href="/pricing.html">返回支付页</a>
  </div>
</body>
</html>`, provider, orderNo, mode))
	})

	engine.GET("/favicon.ico", func(ctx *gin.Context) {
		ctx.Status(http.StatusNoContent)
	})
}

func resolveFrontendDir(configuredDir string) (string, bool) {
	candidates := []string{}
	if configuredDir != "" {
		candidates = append(candidates, configuredDir)
	}
	candidates = append(candidates, "../frontend/site", "frontend/site")

	for _, candidate := range candidates {
		resolved, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		info, err := os.Stat(resolved)
		if err != nil || !info.IsDir() {
			continue
		}
		return resolved, true
	}

	return "", false
}
