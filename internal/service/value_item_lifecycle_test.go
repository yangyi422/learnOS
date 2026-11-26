package service

import (
	"context"
	"errors"
	"learnos/internal/model"
	"learnos/internal/repository"
	"testing"
)

func TestValueLifecycleEffectiveCalendar(t *testing.T) {
	for _, tc := range []struct {
		name, purchase, today string
		events                []model.ValueItemEvent
		days                  int64
	}{
		{"paused across leap month", "2024-02-27", "2024-03-10", []model.ValueItemEvent{{Type: "pause", OccurredOn: "2024-02-29"}}, 3},
		{"resume skips paused days", "2024-02-27", "2024-03-05", []model.ValueItemEvent{{Type: "pause", OccurredOn: "2024-02-29"}, {Type: "resume", OccurredOn: "2024-03-03"}}, 6},
		{"same day cycles count once", "2026-12-31", "2027-01-02", []model.ValueItemEvent{{Type: "pause", OccurredOn: "2026-12-31"}, {Type: "resume", OccurredOn: "2026-12-31"}, {Type: "pause", OccurredOn: "2026-12-31"}, {Type: "resume", OccurredOn: "2027-01-02"}}, 2},
		{"paused terminal freezes", "2026-12-30", "2027-02-02", []model.ValueItemEvent{{Type: "pause", OccurredOn: "2026-12-31"}, {Type: "sold", OccurredOn: "2027-01-10"}}, 2},
		{"active terminal counts day", "2026-12-30", "2027-02-02", []model.ValueItemEvent{{Type: "retired", OccurredOn: "2027-01-01"}}, 3},
		{"accessories do not change formula", "2026-01-01", "2026-01-03", []model.ValueItemEvent{{Type: "maintenance", OccurredOn: "2026-01-02"}, {Type: "accessory", OccurredOn: "2026-01-02"}}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, _ := ValueItemDate(tc.today)
			row := model.ValueItem{PurchaseDate: tc.purchase, Status: "active", Events: tc.events}
			if got := valueEffectiveDays(row, d); got != tc.days {
				t.Fatalf("days %d, want %d", got, tc.days)
			}
		})
	}
}

func TestValueLifecycleAtomicityHistoryAndStatistics(t *testing.T) {
	s, db := valueTestService(t)
	ctx := context.Background()
	d, _ := ValueItemDate("2026-12-30")
	life := 2
	in := ValueItemInput{Name: "生命周期物品", PurchasePriceMinor: "1200", PurchaseDate: "2026-12-30", ExpectedLifetime: &life}
	v, e := s.Save(ctx, 1, 0, in, d)
	if e != nil || len(v.Events) != 1 || v.Events[0].Type != "purchase" || *v.ExpectedDays != 731 || *v.TargetDailyCostMinor != "2" {
		t.Fatal(v, e)
	}
	purchase := v.Events[0]
	transition := func(kind, day string) {
		t.Helper()
		dt, _ := ValueItemDate(day)
		v, e = s.Transition(ctx, 1, v.ID, ValueLifecycleInput{Type: kind, Version: v.Version, Note: "保留操作备注"}, dt)
		if e != nil {
			t.Fatal(kind, e)
		}
	}
	transition("pause", "2026-12-31")
	d, _ = ValueItemDate("2027-01-10")
	frozen, e := s.Get(ctx, 1, v.ID, d)
	if e != nil || frozen.UsedDays != 2 || frozen.DailyCostMinor != "600" {
		t.Fatal(frozen, e)
	}
	stats, e := s.Statistics(ctx, 1, d)
	if e != nil || stats.ActiveCount != 0 || stats.TotalDailyCostMinor != "0" {
		t.Fatal(stats, e)
	}
	if _, e = s.Transition(ctx, 1, v.ID, ValueLifecycleInput{Type: "resume", Version: 1}, d); !errors.Is(e, repository.ErrValueItemConflict) {
		t.Fatal(e)
	}
	if _, e = s.Transition(ctx, 2, v.ID, ValueLifecycleInput{Type: "resume", Version: v.Version}, d); e == nil {
		t.Fatal("foreign owner transition")
	}
	if _, e = s.Transition(ctx, 1, v.ID, ValueLifecycleInput{Type: "pause", Version: v.Version}, d); !errors.Is(e, ErrValueItemInput) {
		t.Fatal(e)
	}
	transition("resume", "2027-01-03")
	d, _ = ValueItemDate("2027-01-04")
	v, e = s.Get(ctx, 1, v.ID, d)
	if e != nil || v.UsedDays != 4 || v.DailyCostMinor != "300" {
		t.Fatal(v, e)
	}
	stats, e = s.Statistics(ctx, 1, d)
	if e != nil || stats.ActiveCount != 1 || stats.TotalDailyCostMinor != "300" {
		t.Fatal(stats, e)
	}
	page, e := s.List(ctx, 1, ValueItemFilter{Page: 1, PageSize: 30}, d)
	if e != nil || page.Items[0].UsedDays != 4 {
		t.Fatal(page, e)
	}
	in.Name = "编辑基本资料"
	in.Version = v.Version
	v, e = s.Save(ctx, 1, v.ID, in, d)
	if e != nil || len(v.Events) != 3 || v.Events[0].ID != purchase.ID || v.Events[0].AmountMinor == nil || *v.Events[0].AmountMinor != 1200 {
		t.Fatal("history lost", v, e)
	}
	in.Version = v.Version
	in.PurchaseDate = "2027-01-01"
	if _, e = s.Save(ctx, 1, v.ID, in, d); !errors.Is(e, ErrValueItemInput) {
		t.Fatal("purchase after pause accepted", e)
	}
	// A failing event insert must roll back the state/version update as well.
	db.Exec(`CREATE TRIGGER value_event_failure BEFORE INSERT ON value_item_events WHEN NEW.type='sold' BEGIN SELECT RAISE(ABORT,'test'); END`)
	if _, e = s.Transition(ctx, 1, v.ID, ValueLifecycleInput{Type: "sold", Version: v.Version}, d); e == nil {
		t.Fatal("event failure accepted")
	}
	got, _ := s.Get(ctx, 1, v.ID, d)
	if got.Status != "active" || got.Version != v.Version || len(got.Events) != 3 {
		t.Fatal("partial transition", got)
	}
	db.Exec("DROP TRIGGER value_event_failure")
	transition("sold", "2027-01-04")
	d, _ = ValueItemDate("2028-01-04")
	got, e = s.Get(ctx, 1, v.ID, d)
	if e != nil || got.UsedDays != 4 || len(got.Events) != 4 {
		t.Fatal(got, e)
	}
	if _, e = s.Transition(ctx, 1, v.ID, ValueLifecycleInput{Type: "resume", Version: v.Version}, d); !errors.Is(e, ErrValueItemInput) {
		t.Fatal(e)
	}
	stats, _ = s.Statistics(ctx, 1, d)
	if stats.ActiveCount != 0 {
		t.Fatal(stats)
	}
	if e = s.Delete(ctx, 1, v.ID, v.Version); e != nil {
		t.Fatal(e)
	}
	var count int64
	db.Model(&model.ValueItemEvent{}).Where("item_id=?", v.ID).Count(&count)
	if count != 0 {
		t.Fatal("orphaned history")
	}
	db.Model(&model.FinanceTransaction{}).Count(&count)
	if count != 0 {
		t.Fatal("created bills")
	}
}

func TestValueExpectedLifetimeValidation(t *testing.T) {
	s, _ := valueTestService(t)
	ctx := context.Background()
	d, _ := ValueItemDate("2024-02-29")
	for _, years := range []int{0, -1, 101} {
		in := ValueItemInput{Name: "x", PurchasePriceMinor: "1", PurchaseDate: "2024-02-29", ExpectedLifetime: &years}
		if _, e := s.Save(ctx, 1, 0, in, d); !errors.Is(e, ErrValueItemInput) {
			t.Fatal(years, e)
		}
	}
	years := 1
	v, e := s.Save(ctx, 1, 0, ValueItemInput{Name: "闰日目标", PurchasePriceMinor: "36500", PurchaseDate: "2024-02-29", ExpectedLifetime: &years}, d)
	if e != nil || *v.ExpectedDays != 365 || *v.TargetDailyCostMinor != "100" || *v.ProgressPercent != 0 {
		t.Fatal(v, e)
	}
}
