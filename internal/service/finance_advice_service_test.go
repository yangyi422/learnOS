package service

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"gorm.io/gorm"
	"learnos/internal/ai"
	"learnos/internal/model"
	"learnos/internal/repository"
)

type adviceRecorder struct {
	req   ai.FinanceAdviceRequest
	calls int
}

func (p *adviceRecorder) GenerateFinanceAdvice(ctx context.Context, r ai.FinanceAdviceRequest) (ai.FinanceAdviceResult, ai.ProviderMeta, error) {
	p.req = r
	p.calls++
	return (&ai.MockProvider{}).GenerateFinanceAdvice(ctx, r)
}

func adviceFixture(t *testing.T) (*FinanceAdviceService, *gorm.DB, uint) {
	t.Helper()
	_, db := financeTestService(t)
	l := model.FinanceLedger{UserID: 1, Name: "test"}
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	s := NewFinanceAdviceService(repository.NewFinanceRepository(db), nil)
	s.now = func() time.Time { return time.Date(2024, 2, 15, 1, 0, 0, 0, time.FixedZone("local", 8*3600)) }
	return s, db, l.ID
}

func TestFinanceAdviceBudget(t *testing.T) {
	s, _, id := adviceFixture(t)
	ctx := t.Context()
	save := func(scope, month, target string) FinanceMonthlyBudgetView {
		t.Helper()
		v, err := s.SaveMonthlyBudget(ctx, 1, id, FinanceMonthlyBudgetInput{Scope: scope, Month: month, Target: target})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	const m = "2024-02"
	if v := save("ledger_default", "", "6000"); v.Month != m || v.Currency != "CNY" || v.EffectiveTargetMinor != "600000" || v.Source != "ledger_default" {
		t.Fatal(v)
	}
	save("month_override", m, "23.05")
	if v := save("ledger_default", m, "12.3"); v.DefaultTargetMinor != "1230" || v.MonthOverrideTargetMinor != "2305" || v.EffectiveTargetMinor != "2305" || v.Source != "month_override" {
		t.Fatal(v)
	}
	if v, err := s.GetMonthlyBudget(ctx, 1, id, "2024-03", "CNY"); err != nil || v.EffectiveTargetMinor != "1230" {
		t.Fatal(v, err)
	}
	if v := save("month_override", m, "0"); v.EffectiveTargetMinor != "1230" || v.MonthOverrideTargetMinor != "" {
		t.Fatal(v)
	}
	if v, err := s.GetMonthlyAdvice(ctx, 1, id, m, ""); err != nil || !v.ShouldAutoRefresh {
		t.Fatal(v, err)
	}
	if v := save("ledger_default", "", ""); v.Source != "none" || v.EffectiveTargetMinor != "" {
		t.Fatal(v)
	}
	for _, bad := range []string{"-1", "-0", "1.001", "1e3", "92233720368547758.08", "abc"} {
		if _, err := s.SaveMonthlyBudget(ctx, 1, id, FinanceMonthlyBudgetInput{Scope: "ledger_default", Target: bad}); !errors.Is(err, ErrFinanceInput) {
			t.Fatal(bad, err)
		}
	}
	for _, bad := range []string{"", "2024-2", "2024-13", "2024-02-01"} {
		if _, err := s.GetMonthlyBudget(ctx, 1, id, bad, ""); !errors.Is(err, ErrFinanceInput) {
			t.Fatal(bad, err)
		}
		if _, err := s.SaveMonthlyBudget(ctx, 1, id, FinanceMonthlyBudgetInput{Scope: "month_override", Month: bad}); !errors.Is(err, ErrFinanceInput) {
			t.Fatal(bad, err)
		}
	}
	if _, err := s.GetMonthlyAdvice(ctx, 2, id, m, ""); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal(err)
	}
}

func TestFinanceAdviceRefresh(t *testing.T) {
	s, db, id := adviceFixture(t)
	ctx := t.Context()
	const m = "2024-02"
	read := func() FinanceMonthlyAdviceView {
		t.Helper()
		v, err := s.GetMonthlyAdvice(ctx, 1, id, m, "")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := read(); v.ShouldAutoRefresh || v.ElapsedDays != 15 || v.RemainingDays != 14 {
		t.Fatal(v)
	}
	if _, err := s.RefreshMonthlyAdvice(ctx, 1, id, m, ""); !errors.Is(err, ai.ErrNotConfigured) {
		t.Fatal(err)
	}
	p := &adviceRecorder{}
	s.provider = p
	add := func(n int, month, kind, currency string) {
		t.Helper()
		tx := model.FinanceTransaction{LedgerID: id, ExternalID: strconv.Itoa(n), OccurredAt: month + "-01 00:00:00", AmountMinor: int64(n), Kind: kind, Currency: currency, Category: "food", Subcategory: "lunch"}
		tx.Note = "private transaction note"
		if err := db.Create(&tx).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 6; i++ {
		add(i, m, "expense", "USD")
	}
	add(100, m, "income", "USD")
	add(101, m, "expense", "CNY")
	add(102, "2023-08", "expense", "USD")
	add(103, "2023-07", "expense", "USD")
	if v := read(); !v.ShouldAutoRefresh || v.Advice != nil || v.CurrentExpenseMinor != "21" || v.Currency != "USD" || v.Stale {
		t.Fatal(v)
	}
	refresh := func() {
		t.Helper()
		v, err := s.RefreshMonthlyAdvice(ctx, 1, id, m, "")
		if err != nil || v.Advice == nil || v.Stale || v.ShouldAutoRefresh || v.Advice.GeneratedDate != "2024-02-15" {
			t.Fatal(v, err)
		}
	}
	refresh()
	r := p.req
	for _, expense := range r.LargeExpenses {
		if expense.Note != "" {
			t.Fatal("AI request includes a transaction note")
		}
	}
	if r.CurrentTxCount != 6 || len(r.Categories) != 1 || r.Categories[0].Count != 6 || len(r.LargeExpenses) != 5 || r.LargeExpenses[4].AmountMinor != 2 || len(r.HistoryMonths) != 1 || r.HistoryMonths[0].ExpenseMinor != 102 {
		t.Fatal(r)
	}
	if v := read(); v.ShouldAutoRefresh || v.Advice == nil || v.Advice.SnapshotExpenseMinor != "21" || p.calls != 1 {
		t.Fatal(v)
	}
	add(7, m, "expense", "USD")
	if v := read(); !v.Stale || v.ShouldAutoRefresh || v.DeltaExpenseMinor != "7" || v.DeltaTxCount != 1 || v.BudgetChanged {
		t.Fatal(v)
	}
	refresh()
	if _, err := s.SaveMonthlyBudget(ctx, 1, id, FinanceMonthlyBudgetInput{Scope: "ledger_default", Target: "10"}); err != nil {
		t.Fatal(err)
	}
	if v := read(); !v.Stale || !v.BudgetChanged || v.ShouldAutoRefresh || v.DeltaExpenseMinor != "0" {
		t.Fatal(v)
	}
	refresh()
	if p.req.EffectiveTargetMinor == nil || *p.req.EffectiveTargetMinor != 1000 {
		t.Fatal(p.req)
	}
	tomorrow := s.now().AddDate(0, 0, 1)
	s.now = func() time.Time { return tomorrow }
	if v := read(); !v.ShouldAutoRefresh || v.Stale {
		t.Fatal(v)
	}
	for month, days := range map[string]int{"2024-01": 31, "2024-03": 0} {
		v, err := s.GetMonthlyAdvice(ctx, 1, id, month, "USD")
		if err != nil || v.ShouldAutoRefresh || v.IsCurrentMonth || v.ElapsedDays != days || v.RemainingDays != 31-days {
			t.Fatal(v, err)
		}
		if _, err = s.RefreshMonthlyAdvice(ctx, 1, id, month, "USD"); !errors.Is(err, ErrFinanceInput) {
			t.Fatal(month, err)
		}
	}
}
