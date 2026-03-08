package handler

import (
	"strings"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"nuoying-ai/backend/internal/aigateway"
	"nuoying-ai/backend/internal/asset"
	"nuoying-ai/backend/internal/auth"
	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/http/response"
	jobpkg "nuoying-ai/backend/internal/job"
	"nuoying-ai/backend/internal/ops"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/refund"
	"nuoying-ai/backend/internal/service/aigwsvc"
	"nuoying-ai/backend/internal/ticket"
	templatepkg "nuoying-ai/backend/internal/template"
)

func LoginByCode(ctx *gin.Context) {
	var req auth.LoginByCodeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := auth.LoginByCode(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func CurrentUser(ctx *gin.Context) {
	response.Success(ctx, auth.CurrentUserFromContext(ctx))
}

func RefreshAccessToken(ctx *gin.Context) {
	var req auth.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := auth.RefreshByToken(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func Logout(ctx *gin.Context) {
	var req auth.LogoutRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	if err := auth.Logout(req); err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, gin.H{"success": true})
}

func CreateUploadToken(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req asset.UploadTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := asset.CreateUploadTokenForUser(currentUser.ID, req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func RegisterAsset(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req asset.RegisterAssetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := asset.RegisterAssetForUser(currentUser.ID, req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func ListAssets(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, gin.H{
		"items": asset.ListByUser(currentUser.ID, ctx.Query("asset_type")),
	})
}

func ListTemplates(ctx *gin.Context) {
	response.Success(ctx, gin.H{"items": templatepkg.List()})
}

func CreateGenerationJob(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req jobpkg.CreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	jobType := strings.TrimSpace(req.JobType)
	if jobType == "" {
		jobType = "preview"
	}
	if jobType == "preview" {
		assetIDs := make([]int64, 0, len(req.GroomAssetIDs)+len(req.BrideAssetIDs))
		assetIDs = append(assetIDs, req.GroomAssetIDs...)
		assetIDs = append(assetIDs, req.BrideAssetIDs...)
		if !asset.OwnsAssets(currentUser.ID, assetIDs) {
			response.BadRequest(ctx, "assets not found")
			return
		}
	} else if req.SelectedResultAssetID > 0 {
		if !asset.OwnsAssets(currentUser.ID, []int64{req.SelectedResultAssetID}) {
			response.BadRequest(ctx, "selected result asset not found")
			return
		}
	}
	result, err := jobpkg.CreateForUser(currentUser.ID, req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	dispatch := aigateway.SubmitJob(currentUser.ID, result)
	if enriched, ok := jobpkg.SetDispatchMeta(result.ID, dispatch.QueueTier, dispatch.ModelTarget, dispatch.AssignedKey); ok {
		result = enriched
	}
	if enriched, ok := jobpkg.SetExecutionMeta(result.ID, aigwsvc.ProtocolOpenAICompatible, aigateway.DispatchMode() != "worker"); ok {
		result = enriched
	}
	response.Success(ctx, result)
}

func ListGenerationJobs(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, gin.H{
		"items": jobpkg.List(jobpkg.ListFilter{
			UserID:      auth.ScopedUserID(currentUser),
			Status:      ctx.Query("status"),
			BeforeID:    parseInt64Query(ctx, "before_id"),
			CreatedFrom: parseTimeQuery(ctx, "created_from"),
			CreatedTo:   parseTimeQuery(ctx, "created_to"),
			Limit:       parsePositiveIntQuery(ctx, "limit", 20),
		}),
	})
}

func GetGenerationJob(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(ctx, "invalid job id")
		return
	}
	result, ok := jobpkg.Get(id)
	if !ok || result.UserID != currentUser.ID {
		response.BadRequest(ctx, "job not found")
		return
	}
	aigateway.SyncJob(result)
	if refreshed, ok := jobpkg.Get(id); ok && refreshed.UserID == currentUser.ID {
		result = refreshed
	}
	response.Success(ctx, result)
}

func ListGenerationJobAttempts(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(ctx, "invalid job id")
		return
	}
	result, ok := jobpkg.Get(id)
	if !ok || result.UserID != currentUser.ID {
		response.BadRequest(ctx, "job not found")
		return
	}
	response.Success(ctx, gin.H{"items": jobpkg.ListAttempts(id)})
}

func ListGenerationJobEvents(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(ctx, "invalid job id")
		return
	}
	result, ok := jobpkg.Get(id)
	if !ok || result.UserID != currentUser.ID {
		response.BadRequest(ctx, "job not found")
		return
	}
	response.Success(ctx, gin.H{"items": jobpkg.ListEvents(id)})
}

func ListOpsGenerationJobs(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, gin.H{
		"items": jobpkg.List(jobpkg.ListFilter{
			UserID:      parseInt64Query(ctx, "user_id"),
			Status:      ctx.Query("status"),
			BeforeID:    parseInt64Query(ctx, "before_id"),
			CreatedFrom: parseTimeQuery(ctx, "created_from"),
			CreatedTo:   parseTimeQuery(ctx, "created_to"),
			Limit:       parsePositiveIntQuery(ctx, "limit", 50),
		}),
	})
}

func ListOpsGenerationAttempts(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, gin.H{
		"items": jobpkg.SearchAttempts(jobpkg.AttemptFilter{
			JobID:              parseInt64Query(ctx, "job_id"),
			Status:             ctx.Query("status"),
			Provider:           ctx.Query("provider"),
			KeyAlias:           ctx.Query("key_alias"),
			ProviderErrorCode: ctx.Query("provider_error_code"),
			BeforeID:           parseInt64Query(ctx, "before_id"),
			CreatedFrom:        parseTimeQuery(ctx, "created_from"),
			CreatedTo:          parseTimeQuery(ctx, "created_to"),
			Limit:              parsePositiveIntQuery(ctx, "limit", 50),
		}),
	})
}

func ListOpsGenerationEvents(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, gin.H{
		"items": jobpkg.SearchEvents(jobpkg.EventFilter{
			UserID:      parseInt64Query(ctx, "user_id"),
			JobID:       parseInt64Query(ctx, "job_id"),
			EventType:   ctx.Query("event_type"),
			BeforeID:    parseInt64Query(ctx, "before_id"),
			CreatedFrom: parseTimeQuery(ctx, "created_from"),
			CreatedTo:   parseTimeQuery(ctx, "created_to"),
			Limit:       parsePositiveIntQuery(ctx, "limit", 50),
		}),
	})
}

func GetOpsGenerationStats(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, jobpkg.GetStats(jobpkg.StatsFilter{
		UserID:      parseInt64Query(ctx, "user_id"),
		CreatedFrom: parseTimeQuery(ctx, "created_from"),
		CreatedTo:   parseTimeQuery(ctx, "created_to"),
		GroupLimit:  parsePositiveIntQuery(ctx, "group_limit", 10),
	}))
}

func ListPaymentMethods(ctx *gin.Context) {
	response.Success(ctx, gin.H{
		"items": payment.ListMethods(ctx.Query("country"), ctx.Query("currency"), ctx.Query("billing_mode")),
	})
}

func CreateOrder(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req order.CreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	if req.SelectedResultAssetID > 0 && !asset.OwnsAssets(currentUser.ID, []int64{req.SelectedResultAssetID}) {
		response.BadRequest(ctx, "selected result asset not found")
		return
	}
	result, err := order.CreateForUser(currentUser.ID, req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func GetOrder(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	result, ok := order.Get(ctx.Param("orderNo"))
	if !ok || (!auth.IsAdmin(currentUser) && result.UserID != currentUser.ID) {
		response.BadRequest(ctx, "order not found")
		return
	}
	response.Success(ctx, result)
}

func CreateCheckoutSession(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req payment.CheckoutRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	orderItem, ok := order.Get(req.OrderNo)
	if !ok || (!auth.IsAdmin(currentUser) && orderItem.UserID != currentUser.ID) {
		response.BadRequest(ctx, "order not found")
		return
	}
	result, err := payment.CreateCheckout(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func GetPaymentSession(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	result, ok := payment.GetSession(ctx.Param("paymentNo"))
	if !ok || (!auth.IsAdmin(currentUser) && result.UserID != currentUser.ID) {
		response.BadRequest(ctx, "payment not found")
		return
	}
	response.Success(ctx, result)
}

func HandlePaymentWebhook(ctx *gin.Context) {
	var req payment.WebhookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	session, orderItem, err := payment.HandleWebhook(ctx.Param("provider"), req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, gin.H{
		"payment": session,
		"order":   orderItem,
	})
}

func ConfirmPayment(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	session, ok := payment.GetSession(ctx.Param("paymentNo"))
	if !ok || (!auth.IsAdmin(currentUser) && session.UserID != currentUser.ID) {
		response.BadRequest(ctx, "payment not found")
		return
	}
	result, orderItem, err := payment.HandleWebhook(session.Provider, payment.WebhookRequest{
		PaymentNo:     session.PaymentNo,
		Event:         "payment.succeeded",
		TransactionID: "manual-confirm",
		Status:        "paid",
	})
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, gin.H{
		"payment": result,
		"order":   orderItem,
	})
}


func ListFulfillments(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, gin.H{"items": fulfillment.SyncWithOrders(order.ListByUser(auth.ScopedUserID(currentUser)))})
}

func EnsureFulfillment(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req fulfillment.EnsureRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	orderItem, ok := order.Get(req.OrderNo)
	if !ok || (!auth.IsAdmin(currentUser) && orderItem.UserID != currentUser.ID) {
		response.BadRequest(ctx, "order not found")
		return
	}
	result, err := fulfillment.Ensure(req.OrderNo)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func GetFulfillment(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	orderItem, ok := order.Get(ctx.Param("orderNo"))
	if !ok || (!auth.IsAdmin(currentUser) && orderItem.UserID != currentUser.ID) {
		response.BadRequest(ctx, "fulfillment not found")
		return
	}
	result, ok := fulfillment.Get(ctx.Param("orderNo"))
	if !ok {
		ensured, err := fulfillment.Ensure(ctx.Param("orderNo"))
		if err != nil {
			response.BadRequest(ctx, "fulfillment not found")
			return
		}
		response.Success(ctx, ensured)
		return
	}
	response.Success(ctx, result)
}

func UpdateFulfillment(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	orderItem, ok := order.Get(ctx.Param("orderNo"))
	if !ok || (!auth.IsAdmin(currentUser) && orderItem.UserID != currentUser.ID) {
		response.BadRequest(ctx, "order not found")
		return
	}
	var req fulfillment.UpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := fulfillment.Update(ctx.Param("orderNo"), req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func GetOpsOverview(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, ops.BuildOverview(auth.ScopedUserID(currentUser)))
}


func ListIssues(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, gin.H{"items": ticket.ListByUser(auth.ScopedUserID(currentUser))})
}

func UpdateIssue(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	owned := false
	issueItems := ticket.ListByUser(auth.ScopedUserID(currentUser))
	for _, item := range issueItems {
		if item.TicketNo == ctx.Param("ticketNo") {
			owned = true
			break
		}
	}
	if !owned {
		response.BadRequest(ctx, "ticket not found")
		return
	}
	var req ticket.UpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := ticket.Update(ctx.Param("ticketNo"), req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func ListRefunds(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, gin.H{"items": refund.ListByUser(auth.ScopedUserID(currentUser))})
}

func CreateRefund(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	var req refund.CreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	orderItem, ok := order.Get(req.OrderNo)
	if !ok || (!auth.IsAdmin(currentUser) && orderItem.UserID != currentUser.ID) {
		response.BadRequest(ctx, "order not found")
		return
	}
	result, err := refund.Create(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func GetReconciliationOverview(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	response.Success(ctx, ops.BuildReconciliation(auth.ScopedUserID(currentUser)))
}

func GetAIGatewayOverview(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, aigateway.BuildOverview(0))
}

func GetAIGatewayConfig(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	response.Success(ctx, aigateway.GetRuntimeConfig())
}

func UpdateAIGatewayConfig(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	var req aigwsvc.RuntimeConfig
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := aigateway.UpdateRuntimeConfig(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func TestAIGatewayProvider(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	var req aigwsvc.ProviderTestRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	result, err := aigateway.TestProvider(req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	response.Success(ctx, result)
}

func SimulateAIGateway(ctx *gin.Context) {
	currentUser := auth.CurrentUserFromContext(ctx)
	if !auth.IsAdmin(currentUser) {
		response.Unauthorized(ctx, "admin role required")
		return
	}
	var req aigwsvc.SimulationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}
	response.Success(ctx, aigateway.Simulate(req))
}

func parsePositiveIntQuery(ctx *gin.Context, key string, defaultValue int) int {
	value, err := strconv.Atoi(ctx.Query(key))
	if err != nil || value <= 0 {
		return defaultValue
	}
	return value
}

func parseInt64Query(ctx *gin.Context, key string) int64 {
	value, err := strconv.ParseInt(ctx.Query(key), 10, 64)
	if err != nil || value < 0 {
		return 0
	}
	return value
}

func parseTimeQuery(ctx *gin.Context, key string) time.Time {
	raw := ctx.Query(key)
	if raw == "" {
		return time.Time{}
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return value
}
