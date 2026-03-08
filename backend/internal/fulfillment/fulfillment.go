package fulfillment

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/asset"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

const (
	StageAwaitingPayment = "awaiting_payment"
	StagePendingReview   = "pending_review"
	StageQueuedForPrint  = "queued_for_print"
	StagePrinting        = "printing"
	StageQCReview        = "qc_review"
	StageReadyToShip     = "ready_to_ship"
	StageShipped         = "shipped"
	StageDelivered       = "delivered"
	StageIssueHold       = "issue_hold"
	StageDigitalPrep     = "digital_preparing"
	StageDigitalReady    = "digital_ready"
	StageCanceled        = "canceled"
)

type HistoryItem struct {
	Stage string    `json:"stage"`
	Label string    `json:"label"`
	Note  string    `json:"note"`
	Time  time.Time `json:"time"`
}

type Item struct {
	OrderNo         string        `json:"order_no"`
	UserID          int64         `json:"user_id"`
	DeliveryType    string        `json:"delivery_type"`
	Stage           string        `json:"stage"`
	StageLabel      string        `json:"stage_label"`
	StageTone       string        `json:"stage_tone"`
	RecipientName   string        `json:"recipient_name"`
	RecipientPhone  string        `json:"recipient_phone"`
	Region          string        `json:"region"`
	City            string        `json:"city"`
	AddressLine1    string        `json:"address_line1"`
	PostalCode      string        `json:"postal_code"`
	Carrier         string        `json:"carrier"`
	TrackingNo      string        `json:"tracking_no"`
	Note            string        `json:"note"`
	SLAText         string        `json:"sla_text"`
	PaymentStatus   string        `json:"payment_status"`
	PaymentProvider string        `json:"payment_provider"`
	Country         string        `json:"country"`
	Currency        string        `json:"currency"`
	PlanName        string        `json:"plan_name"`
	TemplateName    string        `json:"template_name"`
	ResultName      string        `json:"result_name"`
	SelectedResultAssetID int64   `json:"selected_result_asset_id,omitempty"`
	SelectedResultAsset   *asset.Asset `json:"selected_result_asset,omitempty"`
	PrintOptionID   string        `json:"print_option_id"`
	PrintOptionName string        `json:"print_option_name"`
	History         []HistoryItem `json:"history"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type EnsureRequest struct {
	OrderNo string `json:"order_no"`
}

type UpdateRequest struct {
	Stage          string `json:"stage"`
	RecipientName  string `json:"recipient_name"`
	RecipientPhone string `json:"recipient_phone"`
	Region         string `json:"region"`
	City           string `json:"city"`
	AddressLine1   string `json:"address_line1"`
	PostalCode     string `json:"postal_code"`
	Carrier        string `json:"carrier"`
	TrackingNo     string `json:"tracking_no"`
	Note           string `json:"note"`
	TimelineNote   string `json:"timeline_note"`
}

type stageMeta struct {
	Label string
	Tone  string
	Desc  string
}

var (
	fulfillmentMu sync.Mutex
	items         = make(map[string]Item)
)

func stageCatalog(stage string) stageMeta {
	switch stage {
	case StageAwaitingPayment:
		return stageMeta{Label: "待支付", Tone: "slate", Desc: "订单尚未支付完成，暂不进入履约。"}
	case StagePendingReview:
		return stageMeta{Label: "待审核", Tone: "warning", Desc: "已支付，等待确认素材、模板与打印需求。"}
	case StageQueuedForPrint:
		return stageMeta{Label: "待排产", Tone: "warning", Desc: "订单已进入打印队列，等待排版与出片。"}
	case StagePrinting:
		return stageMeta{Label: "打印中", Tone: "accent", Desc: "正在执行打印与后期出片。"}
	case StageQCReview:
		return stageMeta{Label: "质检中", Tone: "accent", Desc: "正在校验成片、色彩、裁切与包装信息。"}
	case StageReadyToShip:
		return stageMeta{Label: "待发货", Tone: "warning", Desc: "质检通过，等待录入物流单号与交付。"}
	case StageShipped:
		return stageMeta{Label: "已发货", Tone: "accent", Desc: "物流单已创建，正在运输途中。"}
	case StageDelivered:
		return stageMeta{Label: "已签收", Tone: "success", Desc: "纸质婚照或电子成片已交付完成。"}
	case StageIssueHold:
		return stageMeta{Label: "异常拦截", Tone: "danger", Desc: "履约异常，需要人工介入处理。"}
	case StageDigitalPrep:
		return stageMeta{Label: "电子交付处理中", Tone: "accent", Desc: "正在准备高清电子成片与下载包。"}
	case StageDigitalReady:
		return stageMeta{Label: "电子成片可下载", Tone: "success", Desc: "高清电子成片已可下载。"}
	case StageCanceled:
		return stageMeta{Label: "已取消", Tone: "danger", Desc: "履约已取消。"}
	default:
		return stageMeta{Label: "待审核", Tone: "warning", Desc: "等待运营确认订单信息。"}
	}
}

func Ensure(orderNo string) (Item, error) {
	if persistence.Enabled() {
		return ensureInDB(orderNo)
	}
	orderItem, ok := order.Get(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	return EnsureByOrder(orderItem), nil
}

func EnsureByOrder(orderItem order.Item) Item {
	if persistence.Enabled() {
		item, err := ensureByOrderInDB(orderItem)
		if err == nil {
			return item
		}
	}
	fulfillmentMu.Lock()
	defer fulfillmentMu.Unlock()

	deliveryType := deliveryTypeByOrder(orderItem)
	stage := defaultStage(orderItem, deliveryType)
	meta := stageCatalog(stage)
	now := time.Now()

	item, ok := items[orderItem.OrderNo]
	if !ok {
		item = Item{
			OrderNo:         orderItem.OrderNo,
			UserID:          orderItem.UserID,
			DeliveryType:    deliveryType,
			Stage:           stage,
			StageLabel:      meta.Label,
			StageTone:       meta.Tone,
			RecipientName:   "Demo User",
			RecipientPhone:  "+86 13800000000",
			Region:          defaultRegion(orderItem.Country),
			City:            defaultCity(orderItem.Country),
			AddressLine1:    defaultAddress(orderItem.Country),
			PostalCode:      defaultPostalCode(orderItem.Country),
			Note:            meta.Desc,
			SLAText:         defaultSLA(deliveryType),
			PaymentStatus:   orderItem.Status,
			Country:         orderItem.Country,
			Currency:        orderItem.Currency,
			PlanName:        orderItem.PlanName,
			TemplateName:    orderItem.TemplateName,
			ResultName:      orderItem.ResultName,
			SelectedResultAssetID: orderItem.SelectedResultAssetID,
			PrintOptionID:   orderItem.PrintOptionID,
			PrintOptionName: orderItem.PrintOptionName,
			History:         []HistoryItem{{Stage: stage, Label: meta.Label, Note: meta.Desc, Time: now}},
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		items[orderItem.OrderNo] = item
		return item
	}

	item.UserID = orderItem.UserID
	item.DeliveryType = deliveryType
	item.PaymentStatus = orderItem.Status
	item.Country = orderItem.Country
	item.Currency = orderItem.Currency
	item.PlanName = orderItem.PlanName
	item.TemplateName = orderItem.TemplateName
	item.ResultName = orderItem.ResultName
	item.SelectedResultAssetID = orderItem.SelectedResultAssetID
	item.PrintOptionID = orderItem.PrintOptionID
	item.PrintOptionName = orderItem.PrintOptionName
	item.SLAText = defaultSLA(deliveryType)
	if item.Stage == StageAwaitingPayment && orderItem.Status == order.StatusPaid {
		item = applyStage(item, stage, "支付已完成，订单进入履约流程。")
	}
	item.UpdatedAt = now
	items[orderItem.OrderNo] = item
	return item
}

func Get(orderNo string) (Item, bool) {
	if persistence.Enabled() {
		return getFromDB(orderNo)
	}
	fulfillmentMu.Lock()
	defer fulfillmentMu.Unlock()
	item, ok := items[orderNo]
	enrichSelectedResultAsset(&item)
	return item, ok
}

func List() []Item {
	if persistence.Enabled() {
		return listFromDB(0)
	}
	fulfillmentMu.Lock()
	defer fulfillmentMu.Unlock()
	result := make([]Item, 0, len(items))
	for _, item := range items {
		enrichSelectedResultAsset(&item)
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result
}

func SyncWithOrders(orderItems []order.Item) []Item {
	for _, orderItem := range orderItems {
		EnsureByOrder(orderItem)
	}
	return List()
}

func Update(orderNo string, req UpdateRequest) (Item, error) {
	if persistence.Enabled() {
		return updateInDB(orderNo, req)
	}
	orderItem, ok := order.Get(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	_ = EnsureByOrder(orderItem)

	fulfillmentMu.Lock()
	defer fulfillmentMu.Unlock()
	item := items[orderNo]

	if value := strings.TrimSpace(req.RecipientName); value != "" {
		item.RecipientName = value
	}
	if value := strings.TrimSpace(req.RecipientPhone); value != "" {
		item.RecipientPhone = value
	}
	if value := strings.TrimSpace(req.Region); value != "" {
		item.Region = value
	}
	if value := strings.TrimSpace(req.City); value != "" {
		item.City = value
	}
	if value := strings.TrimSpace(req.AddressLine1); value != "" {
		item.AddressLine1 = value
	}
	if value := strings.TrimSpace(req.PostalCode); value != "" {
		item.PostalCode = value
	}
	if value := strings.TrimSpace(req.Carrier); value != "" {
		item.Carrier = value
	}
	if value := strings.TrimSpace(req.TrackingNo); value != "" {
		item.TrackingNo = value
	}
	if value := strings.TrimSpace(req.Note); value != "" {
		item.Note = value
	}
	if stage := strings.TrimSpace(req.Stage); stage != "" && stage != item.Stage {
		note := strings.TrimSpace(req.TimelineNote)
		if note == "" {
			note = strings.TrimSpace(req.Note)
		}
		item = applyStage(item, stage, note)
	}
	item.UpdatedAt = time.Now()
	items[orderNo] = item
	return item, nil
}

func applyStage(item Item, stage, note string) Item {
	meta := stageCatalog(stage)
	item.Stage = stage
	item.StageLabel = meta.Label
	item.StageTone = meta.Tone
	if strings.TrimSpace(note) == "" {
		note = meta.Desc
	}
	item.Note = note
	item.History = append([]HistoryItem{{Stage: stage, Label: meta.Label, Note: note, Time: time.Now()}}, item.History...)
	return item
}

func enrichSelectedResultAsset(item *Item) {
	if item == nil || item.SelectedResultAssetID <= 0 {
		return
	}
	assetItem, ok := asset.Get(item.SelectedResultAssetID)
	if !ok {
		return
	}
	item.SelectedResultAsset = &assetItem
}

func deliveryTypeByOrder(orderItem order.Item) string {
	if orderItem.PrintOptionID == "digital-only" {
		return "digital"
	}
	return "print"
}

func defaultStage(orderItem order.Item, deliveryType string) string {
	if orderItem.Status != order.StatusPaid {
		return StageAwaitingPayment
	}
	if deliveryType == "digital" {
		return StageDigitalPrep
	}
	return StagePendingReview
}

func defaultRegion(country string) string {
	if strings.EqualFold(country, "CN") {
		return "中国大陆"
	}
	if strings.TrimSpace(country) == "" {
		return "Global"
	}
	return country
}

func defaultCity(country string) string {
	if strings.EqualFold(country, "CN") {
		return "上海"
	}
	return "Singapore"
}

func defaultAddress(country string) string {
	if strings.EqualFold(country, "CN") {
		return "静安区示例路 88 号"
	}
	return "1 Demo Street"
}

func defaultPostalCode(country string) string {
	if strings.EqualFold(country, "CN") {
		return "200040"
	}
	return "048581"
}

func defaultSLA(deliveryType string) string {
	if deliveryType == "digital" {
		return "预计 5 - 20 分钟交付电子成片"
	}
	return "预计 2 - 5 个工作日完成打印与寄送"
}

func ListByUser(userID int64) []Item {
	if persistence.Enabled() {
		return listFromDB(userID)
	}
	items := List()
	result := make([]Item, 0, len(items))
	for _, item := range items {
		if userID <= 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}
