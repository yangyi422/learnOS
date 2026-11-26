package service

import (
	"context"
	"learnos/internal/model"
	"learnos/internal/repository"
	"time"
)

func valueAnniversary(d time.Time, years int) time.Time {
	last := time.Date(d.Year()+years, d.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := d.Day()
	if day > last {
		day = last
	}
	return time.Date(d.Year()+years, d.Month(), day, 0, 0, 0, 0, time.UTC)
}
func valueLegacyBaseline(row model.ValueItem) bool {
	if row.Status == "active" {
		return false
	}
	for _, e := range row.Events {
		if e.Type == "pause" || e.Type == "resume" || e.Type == "sold" || e.Type == "retired" {
			return false
		}
	}
	return true
}

// Union of inclusive active calendar intervals: purchase/pause dates count,
// resume date counts, same-day transitions never count a day twice.
func valueEffectiveDays(row model.ValueItem, today time.Time) int64 {
	purchase, _ := time.Parse("2006-01-02", row.PurchaseDate)
	start, last := purchase, purchase.AddDate(0, 0, -1)
	active := true
	var total int64
	closeInterval := func(end time.Time) {
		if end.After(today) {
			end = today
		}
		if !start.After(last) {
			start = last.AddDate(0, 0, 1)
		}
		if !end.Before(start) {
			total += (end.Unix()-start.Unix())/86400 + 1
			last = end
		}
	}
	// There is no reliable historical pause date for pre-lifecycle inactive rows.
	// Freeze at their last recorded update and expose this limitation explicitly.
	if valueLegacyBaseline(row) {
		baseline, e := time.Parse("2006-01-02", row.UpdatedAt.Format("2006-01-02"))
		if e != nil || baseline.Before(purchase) {
			baseline = purchase
		}
		closeInterval(baseline)
	} else {
		for _, event := range row.Events {
			d, e := time.Parse("2006-01-02", event.OccurredOn)
			if e != nil || d.After(today) {
				continue
			}
			switch event.Type {
			case "pause":
				if active {
					closeInterval(d)
					active = false
				}
			case "resume":
				if !active {
					start = d
					active = true
				}
			case "sold", "retired":
				if active {
					closeInterval(d)
				}
				active = false
			}
		}
		if active {
			closeInterval(today)
		}
	}
	if total < 1 {
		return 1
	}
	return total
}

type ValueLifecycleInput struct {
	Type    string `json:"type"`
	Version uint   `json:"version"`
	Note    string `json:"note"`
}

func (s *ValueItemService) Transition(ctx context.Context, user, id uint, in ValueLifecycleInput, today time.Time) (ValueItemView, error) {
	row, e := s.repo.Get(ctx, user, id)
	if e != nil {
		return ValueItemView{}, e
	}
	if in.Version == 0 || len([]rune(in.Note)) > 4000 {
		return ValueItemView{}, ErrValueItemInput
	}
	if row.Version != in.Version {
		return ValueItemView{}, repository.ErrValueItemConflict
	}
	status := ""
	switch in.Type {
	case "pause":
		if row.Status == "active" {
			status = "paused"
		}
	case "resume":
		if row.Status == "paused" {
			status = "active"
		}
	case "sold", "retired":
		if row.Status == "active" || row.Status == "paused" {
			status = in.Type
		}
	}
	date := today.Format("2006-01-02")
	if status == "" || date < row.PurchaseDate {
		return ValueItemView{}, ErrValueItemInput
	}
	for _, event := range row.Events {
		if date < event.OccurredOn {
			return ValueItemView{}, ErrValueItemInput
		}
	}
	if valueLegacyBaseline(row) {
		// A resume must first anchor the known frozen count without pretending to
		// know the old pause history. This synthetic boundary is labelled as such.
		baseline := row.UpdatedAt.Format("2006-01-02")
		if baseline > date {
			return ValueItemView{}, ErrValueItemInput
		}
		if baseline < row.PurchaseDate {
			baseline = row.PurchaseDate
		}
		row.Events = append(row.Events, model.ValueItemEvent{Type: "pause", OccurredOn: baseline})
	}
	row, e = s.repo.Transition(ctx, row, status, model.ValueItemEvent{Type: in.Type, OccurredOn: date, Note: in.Note})
	if e != nil {
		return ValueItemView{}, e
	}
	return valueView(row, today), nil
}
