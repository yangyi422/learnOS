package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"learnos/internal/ai"
	"learnos/internal/model"
	"learnos/internal/repository"
)

type FinanceAdviceService struct {
	repo     *repository.FinanceRepository
	provider ai.FinanceAdviceProvider
	now      func() time.Time
}

func NewFinanceAdviceService(repo *repository.FinanceRepository, provider ai.FinanceAdviceProvider) *FinanceAdviceService {
	return &FinanceAdviceService{repo: repo, provider: provider, now: time.Now}
}

type FinanceMonthlyBudgetView struct {
	LedgerID                 uint   `json:"ledger_id"`
	Month                    string `json:"month"`
	Currency                 string `json:"currency"`
	EffectiveTargetMinor     string `json:"effective_target_minor"`
	Source                   string `json:"source"`
	DefaultTargetMinor       string `json:"default_target_minor"`
	MonthOverrideTargetMinor string `json:"month_override_target_minor"`
}

type FinanceMonthlyBudgetInput struct {
	Scope    string `json:"scope"`
	Month    string `json:"month"`
	Currency string `json:"currency"`
	Target   string `json:"target"`
}

type FinanceMonthlyAdviceItemView = ai.FinanceAdviceItem

type FinanceMonthlyAdviceDetailView struct {
	Status               string                         `json:"status"`
	Headline             string                         `json:"headline"`
	SuggestedDailyMinor  string                         `json:"suggested_daily_minor"`
	Items                []FinanceMonthlyAdviceItemView `json:"items"`
	GeneratedDate        string                         `json:"generated_date"`
	GeneratedAt          time.Time                      `json:"generated_at"`
	SnapshotExpenseMinor string                         `json:"snapshot_expense_minor"`
	SnapshotTxCount      int                            `json:"snapshot_tx_count"`
	SnapshotTargetMinor  string                         `json:"snapshot_target_minor"`
	Provider             string                         `json:"provider"`
	Model                string                         `json:"model"`
}

type FinanceMonthlyAdviceView struct {
	LedgerID            uint                            `json:"ledger_id"`
	Month               string                          `json:"month"`
	Currency            string                          `json:"currency"`
	IsCurrentMonth      bool                            `json:"is_current_month"`
	ElapsedDays         int                             `json:"elapsed_days"`
	RemainingDays       int                             `json:"remaining_days"`
	CurrentExpenseMinor string                          `json:"current_expense_minor"`
	CurrentTxCount      int                             `json:"current_tx_count"`
	Budget              FinanceMonthlyBudgetView        `json:"budget"`
	Advice              *FinanceMonthlyAdviceDetailView `json:"advice"`
	Stale               bool                            `json:"stale"`
	DeltaExpenseMinor   string                          `json:"delta_expense_minor"`
	DeltaTxCount        int                             `json:"delta_tx_count"`
	BudgetChanged       bool                            `json:"budget_changed"`
	ShouldAutoRefresh   bool                            `json:"should_auto_refresh"`
}

const (
	defaultBudget  = "ledger_default"
	overrideBudget = "month_override"
	monthLayout    = "2006-01"
)

var adviceCurrency = regexp.MustCompile("^[A-Z]{3}$")

func minorText(n int64) string { return strconv.FormatInt(n, 10) }

type adviceScope struct {
	user            uint
	ledger          model.FinanceLedger
	month, currency string
	start           time.Time
}

func (s *FinanceAdviceService) resolve(ctx context.Context, user, ledger uint, month, currency string) (adviceScope, error) {
	start, err := time.Parse(monthLayout, month)
	if err != nil || start.Year() == 0 || currency != "" && !adviceCurrency.MatchString(currency) {
		return adviceScope{}, ErrFinanceInput
	}
	l, err := s.repo.Ledger(ctx, user, ledger)
	if err != nil {
		return adviceScope{}, err
	}
	if currency == "" {
		currency, err = s.repo.PrimaryCurrency(ctx, ledger, month)
	}
	return adviceScope{user, l, month, currency, start}, err
}

func (s *FinanceAdviceService) budget(ctx context.Context, q adviceScope) (FinanceMonthlyBudgetView, *int64, error) {
	v := FinanceMonthlyBudgetView{LedgerID: q.ledger.ID, Month: q.month, Currency: q.currency, Source: "none"}
	rows, err := s.repo.GetBudgetsForMonth(ctx, q.user, q.ledger.ID, q.month, q.currency)
	var target *int64
	for _, b := range rows {
		if b.Month == "" {
			v.DefaultTargetMinor = minorText(b.TargetMinor)
			if target != nil {
				continue
			}
			v.Source = defaultBudget
		} else {
			v.MonthOverrideTargetMinor = minorText(b.TargetMinor)
			v.Source = overrideBudget
		}
		target = &b.TargetMinor
		v.EffectiveTargetMinor = minorText(*target)
	}
	return v, target, err
}

func (s *FinanceAdviceService) GetMonthlyBudget(ctx context.Context, user, ledger uint, month, currency string) (FinanceMonthlyBudgetView, error) {
	q, err := s.resolve(ctx, user, ledger, month, currency)
	if err != nil {
		return FinanceMonthlyBudgetView{}, err
	}
	v, _, err := s.budget(ctx, q)
	return v, err
}

func (s *FinanceAdviceService) SaveMonthlyBudget(ctx context.Context, user, ledger uint, in FinanceMonthlyBudgetInput) (FinanceMonthlyBudgetView, error) {
	var zero FinanceMonthlyBudgetView
	if in.Scope != defaultBudget && in.Scope != overrideBudget {
		return zero, ErrFinanceInput
	}
	if in.Scope == defaultBudget && in.Month == "" {
		in.Month = s.now().Format(monthLayout)
	}
	var amount int64
	if in.Target != "" {
		n, err := FinanceMoney(in.Target)
		if err != nil || strings.HasPrefix(strings.TrimSpace(in.Target), "-") {
			return zero, ErrFinanceInput
		}
		amount = n
	}
	q, err := s.resolve(ctx, user, ledger, in.Month, in.Currency)
	if err != nil {
		return zero, err
	}
	key := in.Month
	if in.Scope == defaultBudget {
		key = ""
	}
	if amount == 0 {
		err = s.repo.DeleteBudget(ctx, user, ledger, key, q.currency)
	} else {
		err = s.repo.UpsertBudget(ctx, &model.FinanceBudget{UserID: user, LedgerID: ledger, Month: key, Currency: q.currency, TargetMinor: amount})
	}
	if err != nil {
		return zero, err
	}
	v, _, err := s.budget(ctx, q)
	return v, err
}

func (q adviceScope) calendar(now time.Time) FinanceMonthlyAdviceView {
	days := q.start.AddDate(0, 1, -1).Day()
	current := now.Format(monthLayout)
	elapsed := 0
	if q.month == current {
		elapsed = now.Day()
	} else if q.month < current {
		elapsed = days
	}
	return FinanceMonthlyAdviceView{LedgerID: q.ledger.ID, Month: q.month, Currency: q.currency, IsCurrentMonth: q.month == current, ElapsedDays: elapsed, RemainingDays: days - elapsed, DeltaExpenseMinor: "0"}
}

func (s *FinanceAdviceService) GetMonthlyAdvice(ctx context.Context, user, ledger uint, month, currency string) (FinanceMonthlyAdviceView, error) {
	q, err := s.resolve(ctx, user, ledger, month, currency)
	if err != nil {
		return FinanceMonthlyAdviceView{}, err
	}
	return s.read(ctx, q, s.now())
}

func (s *FinanceAdviceService) read(ctx context.Context, q adviceScope, now time.Time) (FinanceMonthlyAdviceView, error) {
	v := q.calendar(now)
	var err error
	v.Budget, _, err = s.budget(ctx, q)
	if err != nil {
		return v, err
	}
	total, count, err := s.repo.ExpenseSnapshot(ctx, q.ledger.ID, q.currency, q.month)
	if err != nil {
		return v, err
	}
	v.CurrentExpenseMinor = minorText(total)
	v.CurrentTxCount = count
	v.ShouldAutoRefresh = v.IsCurrentMonth && (count > 0 || v.Budget.EffectiveTargetMinor != "")
	a, err := s.repo.GetMonthlyAdvice(ctx, q.user, q.ledger.ID, q.month, q.currency)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	var result ai.FinanceAdviceResult
	if err = json.Unmarshal([]byte(a.AdviceJSON), &result); err != nil {
		return v, err
	}
	d := &FinanceMonthlyAdviceDetailView{
		Status: result.Status, Headline: result.Headline, SuggestedDailyMinor: result.SuggestedDailyMinor, Items: result.Items,
		GeneratedDate: a.GeneratedDate, GeneratedAt: a.GeneratedAt, SnapshotExpenseMinor: minorText(a.SnapshotExpenseMinor),
		SnapshotTxCount: a.SnapshotTxCount, Provider: a.Provider, Model: a.Model,
	}
	if a.TargetMinor != nil {
		d.SnapshotTargetMinor = minorText(*a.TargetMinor)
	}
	v.Advice = d
	v.BudgetChanged = d.SnapshotTargetMinor != v.Budget.EffectiveTargetMinor
	v.DeltaExpenseMinor = minorText(total - a.SnapshotExpenseMinor)
	v.DeltaTxCount = count - a.SnapshotTxCount
	v.Stale = v.BudgetChanged || v.DeltaTxCount != 0 || total != a.SnapshotExpenseMinor
	v.ShouldAutoRefresh = v.ShouldAutoRefresh && a.GeneratedDate != now.Format(time.DateOnly)
	return v, nil
}

func (s *FinanceAdviceService) RefreshMonthlyAdvice(ctx context.Context, user, ledger uint, month, currency string) (FinanceMonthlyAdviceView, error) {
	var zero FinanceMonthlyAdviceView
	now := s.now()
	if month != now.Format(monthLayout) {
		return zero, ErrFinanceInput
	}
	q, err := s.resolve(ctx, user, ledger, month, currency)
	if err != nil {
		return zero, err
	}
	if s.provider == nil {
		return zero, ai.ErrNotConfigured
	}
	req, err := s.request(ctx, q, now)
	if err != nil {
		return zero, err
	}
	result, meta, err := s.provider.GenerateFinanceAdvice(ctx, req)
	if err != nil {
		return zero, err
	}
	data, err := json.Marshal(result)
	if err != nil {
		return zero, err
	}
	a := model.FinanceMonthlyAdvice{
		UserID: user, LedgerID: ledger, Month: month, Currency: q.currency,
		GeneratedDate: req.Today, GeneratedAt: now, TargetMinor: req.EffectiveTargetMinor,
		SnapshotExpenseMinor: req.CurrentExpenseMinor, SnapshotTxCount: req.CurrentTxCount,
		AdviceJSON: string(data), Provider: meta.Provider, Model: meta.Model, PromptVersion: meta.PromptVersion,
	}
	if err = s.repo.UpsertMonthlyAdvice(ctx, &a); err != nil {
		return zero, err
	}
	return s.read(ctx, q, s.now())
}

func (s *FinanceAdviceService) request(ctx context.Context, q adviceScope, now time.Time) (ai.FinanceAdviceRequest, error) {
	v := q.calendar(now)
	b, target, err := s.budget(ctx, q)
	if err != nil {
		return ai.FinanceAdviceRequest{}, err
	}
	req := ai.FinanceAdviceRequest{
		LedgerName: q.ledger.Name, Month: q.month, Currency: q.currency, Today: now.Format(time.DateOnly),
		ElapsedDays: v.ElapsedDays, RemainingDays: v.RemainingDays, TotalDays: v.ElapsedDays + v.RemainingDays,
		EffectiveTargetMinor: target, BudgetSource: b.Source,
	}
	from := q.start.AddDate(0, -6, 0).Format(monthLayout)
	groups, err := s.repo.ExpenseGroups(ctx, q.ledger.ID, q.currency, from, q.month+"-32")
	if err != nil {
		return req, err
	}
	// Groups arrive in month order, largest category/subcategory pairs first.
	for _, g := range groups {
		stat := ai.FinanceAdviceCategoryStat{Category: g.Category, Subcategory: g.Subcategory, AmountMinor: g.Total, Count: g.N}
		if g.Month == q.month {
			req.CurrentExpenseMinor, err = checkedFinanceAdd(req.CurrentExpenseMinor, g.Total)
			if err != nil {
				return req, err
			}
			req.CurrentTxCount += g.N
			req.Categories = append(req.Categories, stat)
			continue
		}
		n := len(req.HistoryMonths)
		if n == 0 || req.HistoryMonths[n-1].Month != g.Month {
			req.HistoryMonths = append(req.HistoryMonths, ai.FinanceAdviceHistoryMonth{Month: g.Month})
		}
		h := &req.HistoryMonths[len(req.HistoryMonths)-1]
		h.ExpenseMinor, err = checkedFinanceAdd(h.ExpenseMinor, g.Total)
		if err != nil {
			return req, err
		}
		h.TxCount += g.N
		if len(h.TopCategories) < 5 {
			h.TopCategories = append(h.TopCategories, stat)
		}
	}
	rows, err := s.repo.LargestExpenses(ctx, q.ledger.ID, q.currency, q.month)
	for _, r := range rows {
		req.LargeExpenses = append(req.LargeExpenses, ai.FinanceAdviceLargeExpense{
			OccurredAt: r.OccurredAt, Category: r.Category, Subcategory: r.Subcategory, AmountMinor: r.AmountMinor,
		})
	}
	return req, err
}
