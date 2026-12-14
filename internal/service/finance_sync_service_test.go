package service

import (
	"context"
	"errors"
	"learnos/internal/ai"
	"learnos/internal/model"
	"learnos/internal/repository"
	"strings"
	"testing"
	"time"
)

type syncStub struct {
	d     ai.FinanceSyncParseResult
	req   ai.FinanceSyncParseRequest
	err   error
	calls int
}

func (p *syncStub) ParseFinanceSync(_ context.Context, r ai.FinanceSyncParseRequest) (ai.FinanceSyncParseResult, ai.ProviderMeta, error) {
	p.calls++
	p.req = r
	return p.d, ai.ProviderMeta{}, p.err
}

func TestFinanceSyncLifecycle(t *testing.T) {
	archive, db := financeTestService(t)
	ctx := t.Context()
	p := &syncStub{d: ai.FinanceSyncParseResult{Kind: "支出", Category: "餐饮", Subcategory: "咖啡", Amount: "28.50", Confidence: "high", Tags: []string{"工作", "#工作"}, Account: "卡"}}
	s := NewFinanceSyncService(repository.NewFinanceRepository(db), p)
	cfg, err := s.UpdateConfig(ctx, 1, FinanceSyncConfigInput{"主账本", "拿铁归咖啡"})
	if err != nil || cfg.DefaultLedgerName != "主账本" {
		t.Fatal(err)
	}
	in := FinanceSyncInput{SourceText: "  OCR ", CapturedAt: "2026-12-01 10:00:00", IdempotencyKey: "key"}
	a, err := s.Sync(ctx, 1, in)
	if err != nil || a.Record.Status != "auto_recorded" || a.Record.TransactionID == nil || !strings.Contains(a.Message, "-28.50") || p.req.RulesText != cfg.RulesText || a.Record.LedgerName != "主账本" {
		t.Fatal(a, err)
	}
	var row model.FinanceTransaction
	if err = db.First(&row, *a.Record.TransactionID).Error; err != nil || row.AmountMinor != 2850 || row.TagsJSON != `["工作"]` || !strings.Contains(row.RawJSON, "iOS快捷指令") || row.ContentHash != hashFinance([]byte(row.RawJSON)) {
		t.Fatal(row, err)
	}
	filter := FinanceFilter{Currency: "CNY", From: "2026-12-01", To: "2026-12-31", Page: 1, PageSize: 20}
	list, err := archive.Transactions(ctx, 1, a.Record.LedgerID, filter)
	if err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != row.ID || list.Items[0].OccurredAt != in.CapturedAt {
		t.Fatal("missing transaction", err)
	}
	detail, err := archive.Transaction(ctx, 1, a.Record.LedgerID, row.ID)
	if err != nil || detail.Raw["账户1"] != "卡" || detail.Raw["来源"] != "iOS快捷指令" || detail.Source != "iOS快捷指令" {
		t.Fatal("missing raw details", err)
	}
	totals, err := archive.Summary(ctx, 1, a.Record.LedgerID, filter)
	if err != nil || totals.Count != 1 || totals.Expense != 2850 {
		t.Fatal("missing summary", err)
	}
	cfg, err = s.GetConfig(ctx, 1)
	if err != nil || len(cfg.KnownCategories) != 1 || cfg.KnownCategories[0] != (ai.FinanceSyncCategoryOption{Category: "餐饮", Subcategory: "咖啡"}) || cfg.RulesText != "拿铁归咖啡" || cfg.DefaultLedgerName != "主账本" {
		t.Fatal(cfg, err)
	}
	for _, retry := range []FinanceSyncInput{{SourceText: "changed", IdempotencyKey: "key"}, {SourceText: in.SourceText}, {SourceText: "OCR"}} {
		b, e := s.Sync(ctx, 1, retry)
		if e != nil || !b.Deduplicated || b.Record.ID != a.Record.ID || p.calls != 1 {
			t.Fatal(b, e)
		}
	}
	if err = db.Model(&a.Record).Update("created_at", time.Now().Add(-6*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	p.d.Confidence = "low"
	b, err := s.Sync(ctx, 1, FinanceSyncInput{SourceText: in.SourceText})
	if err != nil || b.Deduplicated || b.Record.Status != "needs_review" || b.Record.SourceText != in.SourceText || len(p.req.KnownCategories) != 1 || p.req.KnownCategories[0] != cfg.KnownCategories[0] {
		t.Fatal(b, err)
	}
	fix := FinanceSyncCorrection{Kind: "收入", Amount: "3.001", Category: "退款", OccurredAt: in.CapturedAt}
	if _, e := s.ConfirmRecord(ctx, 1, b.Record.ID, fix); e == nil {
		t.Fatal("precision")
	}
	fix.Amount = "3.00"
	if _, e := s.ConfirmRecord(ctx, 2, b.Record.ID, fix); e == nil {
		t.Fatal("ownership")
	}
	var confirmedID uint
	for range 2 {
		c, e := s.ConfirmRecord(ctx, 1, b.Record.ID, fix)
		if e != nil || c.Status != "confirmed" || c.TransactionID == nil {
			t.Fatal(c, e)
		}
		if confirmedID != 0 && confirmedID != *c.TransactionID {
			t.Fatal("confirmation created a second transaction")
		}
		confirmedID = *c.TransactionID
	}
	var ledger model.FinanceLedger
	if err = db.First(&ledger, a.Record.LedgerID).Error; err != nil {
		t.Fatal(err)
	}
	summary, e := archive.Summary(ctx, 1, ledger.ID, FinanceFilter{Currency: "CNY", From: "2026-12-01", To: "2026-12-31", Page: 1, PageSize: 20})
	if e != nil || summary.Count != 2 || summary.Expense != 2850 || summary.Income != 300 || ledger.Revision != 2 {
		t.Fatal(summary, e, ledger)
	}
	p.err = errors.New("PRIVATE")
	bad, e := s.Sync(ctx, 1, FinanceSyncInput{SourceText: "other"})
	if e != nil || bad.Record.Status != "needs_review" || bad.Record.SourceText != "other" || bad.Record.ErrorMessage == "" || bad.Record.TransactionID != nil || strings.Contains(bad.Record.ErrorMessage+bad.Message+bad.Record.ParsedJSON, "PRIVATE") {
		t.Fatal(bad, e)
	}
	page, e := s.ListRecords(ctx, 1, "needs_review", 1, 1)
	if e != nil || page.Total != 1 || page.NeedsReviewCount != 1 || len(page.Items) != 1 {
		t.Fatal(page, e)
	}
	ignored, e := s.IgnoreRecord(ctx, 1, bad.Record.ID)
	if e != nil || ignored.Status != "ignored" {
		t.Fatal(ignored, e)
	}
	if _, e = s.ConfirmRecord(ctx, 1, ignored.ID, fix); e == nil {
		t.Fatal("ignored")
	}
	preview, e := archive.Preview(ctx, 1, FinancePreviewInput{LedgerName: "主账本", Complete: true, From: "2026-12-01", To: "2026-12-31"}, financeCSV(financeRow("csv", in.CapturedAt, "支出", "1", "餐饮", "", "", "")))
	if e != nil || preview.Batch == nil || preview.Batch.Missing != 0 {
		t.Fatal(preview, e)
	}
}
func TestFinanceSyncReview(t *testing.T) {
	_, db := financeTestService(t)
	p := &syncStub{}
	s := NewFinanceSyncService(repository.NewFinanceRepository(db), p)
	for _, v := range []struct{ amount, confidence, reason string }{{"0", "high", ""}, {"1.234", "high", ""}, {"2", "medium", ""}, {"3", "high", "不确定"}, {"1e2", "high", ""}} {
		p.d = ai.FinanceSyncParseResult{Kind: "收入", Category: "工资", Amount: v.amount, Confidence: v.confidence, UnclearReason: v.reason}
		r, err := s.Sync(t.Context(), 1, FinanceSyncInput{SourceText: v.amount})
		if err != nil || r.Record.Status != "needs_review" || r.Record.TransactionID != nil || r.Record.SourceText != v.amount || r.Record.UnclearReason != v.reason || r.Record.ErrorMessage == "" || r.Record.ParsedJSON == "" {
			t.Fatal(r, err)
		}
	}
	var count int64
	if err := db.Model(&model.FinanceTransaction{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("unexpected posted transactions", count, err)
	}
}
func TestFinanceSyncValidation(t *testing.T) {
	d := ai.FinanceSyncParseResult{Kind: "支出", Amount: "28.50", OccurredAt: "2026-01-01 10:00:00", Category: "餐饮", Tags: []string{"工作", "#工作"}}
	row, err := syncRow(&d)
	if err != nil || row.Kind != "expense" || row.AmountMinor != 2850 || row.Currency != "CNY" || row.TagsJSON != `["工作"]` || row.ContentHash != hashFinance([]byte(row.RawJSON)) {
		t.Fatal(row, err)
	}
	for _, amount := range []string{"", "0", "-0.00", "1e2", "0.101", "10000000000", "NaN"} {
		bad := d
		bad.Amount = amount
		if _, err = syncRow(&bad); err == nil {
			t.Fatal(amount)
		}
	}
	for _, change := range []func(*ai.FinanceSyncParseResult){
		func(d *ai.FinanceSyncParseResult) { d.Kind = "消费" },
		func(d *ai.FinanceSyncParseResult) { d.Category = " " },
		func(d *ai.FinanceSyncParseResult) { d.OccurredAt = "2026-02-29 10:00:00" },
		func(d *ai.FinanceSyncParseResult) { d.Currency = "cny" },
	} {
		bad := d
		change(&bad)
		if _, err = syncRow(&bad); err == nil {
			t.Fatal(bad)
		}
	}
	d.Kind = "转账"
	d.Category = ""
	d.Amount = "-0.01"
	if row, err = syncRow(&d); err != nil || row.AmountMinor != -1 {
		t.Fatal(row, err)
	}
}
