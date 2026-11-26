package service

import (
	"context"
	"errors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"learnos/internal/model"
	"learnos/internal/repository"
	"path/filepath"
	"testing"
)

func valueTestService(t *testing.T) (*ValueItemService, *gorm.DB) {
	t.Helper()
	db, e := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "value.db")), &gorm.Config{Logger: logger.Discard})
	if e != nil {
		t.Fatal(e)
	}
	if e = db.AutoMigrate(&model.ValueItem{}, &model.ValueItemEvent{}, &model.FinanceTransaction{}); e != nil {
		t.Fatal(e)
	}
	conn, _ := db.DB()
	t.Cleanup(func() { conn.Close() })
	return NewValueItemService(repository.NewValueItemRepository(db)), db
}
func TestValueCalendarAndProjections(t *testing.T) {
	for _, tc := range []struct {
		purchase, today string
		days            int64
	}{{"2026-12-31", "2027-01-01", 2}, {"2024-02-28", "2024-03-01", 3}, {"2025-02-28", "2025-03-01", 2}, {"2026-01-01", "2026-01-01", 1}, {"2026-01-03", "2026-01-01", 1}, {"1900-01-01", "9996-01-01", 2957004}} {
		d, e := ValueItemDate(tc.today)
		if e != nil {
			t.Fatal(e)
		}
		got := valueUsedDays(tc.purchase, d)
		if got != tc.days {
			t.Errorf("%+v: %d", tc, got)
		}
	}
	d, _ := ValueItemDate("2024-02-29")
	v := valueView(model.ValueItem{PurchasePriceMinor: 100, PurchaseDate: "2024-02-29"}, d)
	if v.DailyCostMinor != "100" || v.Projections[0].Date != "2025-02-28" || v.Projections[0].UsedDays != 366 {
		t.Fatal(v)
	}
	for _, raw := range []string{"2026-02-30", "2026-1-01", "2026-01-01T00:00:00Z", "1899-01-01", "9997-01-01"} {
		if _, e := ValueItemDate(raw); !errors.Is(e, ErrValueItemInput) {
			t.Fatal(raw, e)
		}
	}
}
func TestValueCRUDPrecisionAndIsolation(t *testing.T) {
	s, db := valueTestService(t)
	ctx := context.Background()
	today, _ := ValueItemDate("2026-01-03")
	input := ValueItemInput{Name: "测试物品", PurchasePriceMinor: "1", PurchaseDate: "2026-01-01"}
	var first ValueItemView
	for i := 0; i < 3; i++ {
		v, e := s.Save(ctx, 1, 0, input, today)
		if e != nil {
			t.Fatal(e)
		}
		if v.DailyCostMinor != "0" || v.UsedDays != 3 || v.Category != "未分类" {
			t.Fatal(v)
		}
		first = v
	}
	for _, status := range []string{"paused", "sold", "retired"} {
		if e := db.Create(&model.ValueItem{UserID: 1, Name: status, PurchasePriceMinor: 999999999999, PurchaseDate: "2026-01-01", Category: "独立分类", Status: status}).Error; e != nil {
			t.Fatal(e)
		}
	}
	if _, e := s.Save(ctx, 2, 0, ValueItemInput{Name: "另一个用户", PurchasePriceMinor: "999999999999", PurchaseDate: "2026-01-01"}, today); e != nil {
		t.Fatal(e)
	}
	stats, e := s.Statistics(ctx, 1, today)
	if e != nil || stats.ActiveCount != 3 || stats.TotalPurchaseMinor != "3" || stats.TotalDailyCostMinor != "1" {
		t.Fatal("sum before rounding", stats, e)
	}
	input.Name = "已修改"
	input.Version = first.Version
	input.PurchasePriceMinor = "0"
	input.Category = "自定义"
	v, e := s.Save(ctx, 1, first.ID, input, today)
	if e != nil || v.Version != 2 || v.PurchasePriceMinor != 0 {
		t.Fatal(v, e)
	}
	if _, e = s.Save(ctx, 1, first.ID, input, today); !errors.Is(e, repository.ErrValueItemConflict) {
		t.Fatal("stale write", e)
	}
	if _, e = s.Get(ctx, 2, first.ID, today); !errors.Is(e, gorm.ErrRecordNotFound) {
		t.Fatal("owner isolation", e)
	}
	if e = s.Delete(ctx, 1, first.ID, 1); !errors.Is(e, repository.ErrValueItemConflict) {
		t.Fatal(e)
	}
	if e = s.Delete(ctx, 1, first.ID, 2); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Get(ctx, 1, first.ID, today); !errors.Is(e, gorm.ErrRecordNotFound) {
		t.Fatal(e)
	}
	var count int64
	db.Model(&model.FinanceTransaction{}).Count(&count)
	if count != 0 {
		t.Fatal("created a bill", count)
	}
	for _, bad := range []ValueItemInput{{Name: "", PurchasePriceMinor: "1", PurchaseDate: "2026-01-01"}, {Name: "x", PurchasePriceMinor: "1.23", PurchaseDate: "2026-01-01"}, {Name: "x", PurchasePriceMinor: "-1", PurchaseDate: "2026-01-01"}, {Name: "x", PurchasePriceMinor: "1000000000000", PurchaseDate: "2026-01-01"}, {Name: "x", PurchasePriceMinor: "1", PurchaseDate: "2026-02-30"}, {Name: "x", PurchasePriceMinor: "1", PurchaseDate: "2026-01-04"}} {
		if _, e = s.Save(ctx, 1, 0, bad, today); !errors.Is(e, ErrValueItemInput) {
			t.Fatal(bad, e)
		}
	}
}
func TestValueFilterExactSortAndPagination(t *testing.T) {
	s, _ := valueTestService(t)
	ctx := context.Background()
	d, _ := ValueItemDate("2026-01-04")
	for _, in := range []ValueItemInput{{Name: "Alpha 手机", Category: "电子产品", PurchasePriceMinor: "1", PurchaseDate: "2026-01-01"}, {Name: "Beta 手机", Category: "电子产品", PurchasePriceMinor: "1", PurchaseDate: "2026-01-02"}, {Name: "桌椅", Category: "家具", PurchasePriceMinor: "400", PurchaseDate: "2026-01-03"}} {
		if _, e := s.Save(ctx, 1, 0, in, d); e != nil {
			t.Fatal(e)
		}
	}
	for _, sortKey := range []string{"purchase_date", "purchase_price", "daily_cost", "used_days"} {
		f := ValueItemFilter{Sort: sortKey, Order: "asc", Page: 1, PageSize: 1}
		p, e := s.List(ctx, 1, f, d)
		if e != nil || p.Total != 3 || len(p.Items) != 1 {
			t.Fatal(sortKey, p, e)
		}
		if sortKey == "daily_cost" && p.Items[0].Name != "Alpha 手机" {
			t.Fatal("rounded costs must not drive sorting", p)
		}
	}
	p, e := s.List(ctx, 1, ValueItemFilter{Search: "ALPHA", Category: "电子产品", Page: 1, PageSize: 30}, d)
	if e != nil || p.Total != 1 || p.Items[0].Name != "Alpha 手机" {
		t.Fatal(p, e)
	}
	p, e = s.List(ctx, 1, ValueItemFilter{Page: 100, PageSize: 30}, d)
	if e != nil || len(p.Items) != 0 || p.Total != 3 {
		t.Fatal(p, e)
	}
	for _, f := range []ValueItemFilter{{Page: 0, PageSize: 30}, {Page: 1, PageSize: 101}, {Page: 1, PageSize: 30, Sort: "name; DROP TABLE value_items"}, {Page: 1, PageSize: 30, Order: "invalid"}} {
		if _, e = s.List(ctx, 1, f, d); !errors.Is(e, ErrValueItemInput) {
			t.Fatal(f, e)
		}
	}
}
