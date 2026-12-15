package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"learnos/internal/ai"
	"learnos/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *Handler) financeAdviceScope(c *gin.Context) (uint, uint, bool) {
	user, ok := projectUserID(c)
	if !ok {
		return 0, 0, false
	}
	ledger, ok := projectPathID(c, "ledger")
	if !ok {
		return 0, 0, false
	}
	if h.financeAdviceService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "FINANCE_ADVICE_UNAVAILABLE", "message": "预算与开销建议服务暂不可用。", "retryable": true}})
		return 0, 0, false
	}
	return user, ledger, true
}

func readFinanceAdviceBody(c *gin.Context, dst any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	if err != nil || json.Unmarshal(body, dst) != nil {
		financeError(c, service.ErrFinanceInput)
		return false
	}
	return true
}

func (h *Handler) FinanceMonthlyBudget(c *gin.Context) {
	user, ledger, ok := h.financeAdviceScope(c)
	if !ok {
		return
	}
	view, err := h.financeAdviceService.GetMonthlyBudget(c.Request.Context(), user, ledger, c.Query("month"), c.Query("currency"))
	financeData(c, view, err)
}

func (h *Handler) SaveFinanceMonthlyBudget(c *gin.Context) {
	user, ledger, ok := h.financeAdviceScope(c)
	var in struct {
		Scope    string  `json:"scope"`
		Month    string  `json:"month"`
		Currency string  `json:"currency"`
		Target   *string `json:"target"`
	}
	if !ok || !readFinanceAdviceBody(c, &in) {
		return
	}
	if in.Target == nil {
		financeError(c, service.ErrFinanceInput)
		return
	}
	view, err := h.financeAdviceService.SaveMonthlyBudget(c.Request.Context(), user, ledger, service.FinanceMonthlyBudgetInput{
		Scope: in.Scope, Month: in.Month, Currency: in.Currency, Target: *in.Target,
	})
	financeData(c, view, err)
}

func logFinanceAdviceError(operation string, err error) {
	if err == nil || errors.Is(err, service.ErrFinanceInput) || errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	var provider *ai.ProviderError
	if errors.As(err, &provider) {
		log.Printf("operation=%s error_type=%T code=%v status_code=%d", operation, provider, safeFinanceAdviceReason(provider.Code), provider.StatusCode)
		return
	}
	log.Printf("operation=%s error_type=%T err=%v", operation, err, safeFinanceAdviceReason(err))
}

func safeFinanceAdviceReason(err error) string {
	for _, reason := range []error{ai.ErrNotConfigured, ai.ErrTimeout, ai.ErrProvider, ai.ErrRateLimited,
		ai.ErrNetworkError, ai.ErrInvalidResponse, ai.ErrEmptyContent, context.Canceled, context.DeadlineExceeded} {
		if errors.Is(err, reason) {
			return reason.Error()
		}
	}
	return "unknown"
}

func (h *Handler) FinanceMonthlyAdvice(c *gin.Context) {
	user, ledger, ok := h.financeAdviceScope(c)
	if !ok {
		return
	}
	view, err := h.financeAdviceService.GetMonthlyAdvice(c.Request.Context(), user, ledger, c.Query("month"), c.Query("currency"))
	logFinanceAdviceError("finance_advice_get", err)
	financeData(c, view, err)
}

func (h *Handler) RefreshFinanceMonthlyAdvice(c *gin.Context) {
	user, ledger, ok := h.financeAdviceScope(c)
	var in struct {
		Month    string `json:"month"`
		Currency string `json:"currency"`
	}
	if !ok || !readFinanceAdviceBody(c, &in) {
		return
	}
	view, err := h.financeAdviceService.RefreshMonthlyAdvice(c.Request.Context(), user, ledger, in.Month, in.Currency)
	logFinanceAdviceError("finance_advice_refresh", err)
	switch {
	case errors.Is(err, ai.ErrNotConfigured):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "AI_NOT_CONFIGURED", "message": "请先在设置中配置 AI 模型。", "retryable": false}})
	case errors.Is(err, ai.ErrRateLimited):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"code": "AI_RATE_LIMITED", "message": "AI 请求过于频繁，请稍后重试。", "retryable": true}})
	case errors.Is(err, ai.ErrNetworkError):
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"code": "AI_NETWORK_ERROR", "message": "无法连接 AI 服务，请检查网络或配置后重试。", "retryable": true}})
	case errors.Is(err, ai.ErrProvider):
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"code": "AI_PROVIDER_ERROR", "message": "AI 服务返回异常，请检查模型配置或稍后重试。", "retryable": true}})
	case errors.Is(err, ai.ErrInvalidResponse), errors.Is(err, ai.ErrEmptyContent), errors.Is(err, ai.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"code": "AI_ADVICE_FAILED", "message": "暂时无法生成开销建议，请稍后重试。", "retryable": true}})
	default:
		financeData(c, view, err)
	}
}
