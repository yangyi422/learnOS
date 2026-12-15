package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"learnos/internal/model"
	"learnos/internal/service"
)

var widgetCurrencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

type financeWidgetSummaryResponse struct {
	LedgerID            uint       `json:"ledger_id"`
	LedgerName          string     `json:"ledger_name"`
	Month               string     `json:"month"`
	Date                string     `json:"date"`
	Currency            string     `json:"currency"`
	MonthExpenseMinor   string     `json:"month_expense_minor"`
	TodayExpenseMinor   string     `json:"today_expense_minor"`
	TodayTxCount        int        `json:"today_tx_count"`
	BudgetTargetMinor   string     `json:"budget_target_minor"`
	SuggestedDailyMinor string     `json:"suggested_daily_minor"`
	AdviceStatus        string     `json:"advice_status"`
	AdviceHeadline      string     `json:"advice_headline"`
	AdviceGeneratedAt   *time.Time `json:"advice_generated_at"`
	AdviceStale         bool       `json:"advice_stale"`
}

// FinanceWidgetSummary serves a read-only compact snapshot for external
// widgets (e.g. iOS Scriptable): current month expense, today expense, and
// cached monthly AI advice without triggering any live LLM call.
func (h *Handler) FinanceWidgetSummary(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	if h.finance == nil {
		financeError(c, gorm.ErrInvalidDB)
		return
	}

	var requestedLedgerID uint
	if rawLedger := strings.TrimSpace(c.Query("ledger_id")); rawLedger != "" {
		parsed, err := strconv.ParseUint(rawLedger, 10, 64)
		if err != nil || parsed == 0 {
			financeError(c, service.ErrFinanceInput)
			return
		}
		requestedLedgerID = uint(parsed)
	}

	requestedCurrency := strings.TrimSpace(c.Query("currency"))
	if requestedCurrency != "" && !widgetCurrencyPattern.MatchString(requestedCurrency) {
		financeError(c, service.ErrFinanceInput)
		return
	}

	now := time.Now()
	month := now.Format("2006-01")
	date := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, -1)

	ctx := c.Request.Context()
	ledger, found, err := h.resolveWidgetLedger(ctx, userID, requestedLedgerID)
	if err != nil {
		financeError(c, err)
		return
	}
	if !found {
		currency := requestedCurrency
		if currency == "" {
			currency = "CNY"
		}
		c.Header("Cache-Control", "private, no-store")
		c.JSON(http.StatusOK, gin.H{"data": financeWidgetSummaryResponse{
			Month:             month,
			Date:              date,
			Currency:          currency,
			MonthExpenseMinor: "0",
			TodayExpenseMinor: "0",
		}})
		return
	}

	monthFilter := service.FinanceFilter{
		From:     monthStart.Format("2006-01-02"),
		To:       monthEnd.Format("2006-01-02"),
		Currency: requestedCurrency,
		Page:     1,
		PageSize: 1,
	}
	monthSummary, err := h.finance.Summary(ctx, userID, ledger.ID, monthFilter)
	if err != nil {
		financeError(c, err)
		return
	}

	currency := requestedCurrency
	if currency == "" {
		currency = monthSummary.Currency
	}
	if currency == "" {
		allSummary, allErr := h.finance.Summary(ctx, userID, ledger.ID, service.FinanceFilter{Page: 1, PageSize: 1})
		if allErr == nil && allSummary.Currency != "" {
			currency = allSummary.Currency
		}
	}
	if currency == "" {
		currency = "CNY"
	}

	todayPage, err := h.finance.Transactions(ctx, userID, ledger.ID, service.FinanceFilter{
		From:     date,
		To:       date,
		Currency: currency,
		Kind:     "expense",
		Page:     1,
		PageSize: 1,
	})
	if err != nil {
		financeError(c, err)
		return
	}

	resp := financeWidgetSummaryResponse{
		LedgerID:          ledger.ID,
		LedgerName:        ledger.Name,
		Month:             month,
		Date:              date,
		Currency:          currency,
		MonthExpenseMinor: strconv.FormatInt(monthSummary.Expense, 10),
		TodayExpenseMinor: strconv.FormatInt(todayPage.Expense, 10),
		TodayTxCount:      todayPage.Total,
	}

	if h.financeAdviceService != nil {
		adviceView, adviceErr := h.financeAdviceService.GetMonthlyAdvice(ctx, userID, ledger.ID, month, currency)
		if adviceErr == nil {
			resp.BudgetTargetMinor = adviceView.Budget.EffectiveTargetMinor
			resp.AdviceStale = adviceView.Stale
			if adviceView.Advice != nil {
				resp.AdviceStatus = adviceView.Advice.Status
				resp.AdviceHeadline = adviceView.Advice.Headline
				resp.SuggestedDailyMinor = adviceView.Advice.SuggestedDailyMinor
				ts := adviceView.Advice.GeneratedAt
				resp.AdviceGeneratedAt = &ts
			}
		}
	}

	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *Handler) resolveWidgetLedger(ctx context.Context, userID, requestedLedgerID uint) (model.FinanceLedger, bool, error) {
	ledgers, err := h.finance.Ledgers(ctx, userID)
	if err != nil {
		return model.FinanceLedger{}, false, err
	}
	if requestedLedgerID != 0 {
		for _, item := range ledgers {
			if item.ID == requestedLedgerID {
				return item, true, nil
			}
		}
		return model.FinanceLedger{}, false, gorm.ErrRecordNotFound
	}
	if len(ledgers) == 0 {
		return model.FinanceLedger{}, false, nil
	}
	if h.financeSyncService != nil {
		if cfg, cfgErr := h.financeSyncService.GetConfig(ctx, userID); cfgErr == nil && strings.TrimSpace(cfg.DefaultLedgerName) != "" {
			for _, item := range ledgers {
				if item.Name == cfg.DefaultLedgerName {
					return item, true, nil
				}
			}
		}
	}
	return ledgers[0], true, nil
}
