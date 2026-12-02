package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"learnos/internal/model"
	"learnos/internal/repository"
)

var (
	ErrCalendarInput    = errors.New("invalid life calendar input")
	ErrCalendarNotFound = errors.New("life calendar item not found")
)

type LifeCalendarService struct {
	repo *repository.LifeCalendarRepository
}

func NewLifeCalendarService(repo *repository.LifeCalendarRepository) *LifeCalendarService {
	return &LifeCalendarService{repo: repo}
}

type PeriodSummary struct {
	AvgCycleDays     int          `json:"avg_cycle_days"`
	AvgDurationDays  int          `json:"avg_duration_days"`
	BasedOnCycles    int          `json:"based_on_cycles"`
	Ongoing          bool         `json:"ongoing"`
	OngoingCycleID   uint         `json:"ongoing_cycle_id,omitempty"`
	OngoingStartDate string       `json:"ongoing_start_date,omitempty"`
	OngoingDayNumber int          `json:"ongoing_day_number,omitempty"`
	LastStartDate    string       `json:"last_start_date,omitempty"`
	PredictedStart   string       `json:"predicted_start,omitempty"`
	PredictedEnd     string       `json:"predicted_end,omitempty"`
	DaysUntilNext    *int         `json:"days_until_next,omitempty"`
	PredictedWindows []DateSpan   `json:"predicted_windows"`
	ActualWindows    []PeriodSpan `json:"actual_windows"`
}

type DateSpan struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type PeriodSpan struct {
	ID        uint   `json:"id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Ongoing   bool   `json:"ongoing"`
	FlowLevel string `json:"flow_level,omitempty"`
	PainLevel string `json:"pain_level,omitempty"`
	Note      string `json:"note,omitempty"`
}

type IntimacyStats struct {
	MonthCount    int    `json:"month_count"`
	YearCount     int    `json:"year_count"`
	DaysSinceLast *int   `json:"days_since_last,omitempty"`
	LastDate      string `json:"last_date,omitempty"`
}

type CalendarOccurrence struct {
	Key          string `json:"key"`
	SourceID     uint   `json:"source_id,omitempty"`
	BuiltIn      bool   `json:"built_in"`
	Date         string `json:"date"`
	Title        string `json:"title"`
	BadgeLabel   string `json:"badge_label,omitempty"`
	Kind         string `json:"kind"` // "birthday" | "anniversary" | "holiday" | "couple"
	CalendarType string `json:"calendar_type"`
	Note         string `json:"note,omitempty"`
}

type CalendarDayMeta struct {
	Date       string `json:"date"`
	LunarLabel string `json:"lunar_label"`
}

type CalendarReminder struct {
	Key       string `json:"key"`
	Kind      string `json:"kind"` // "period" | "birthday" | "anniversary" | "holiday"
	Date      string `json:"date"`
	DaysUntil int    `json:"days_until"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
}

type CalendarMonthView struct {
	Month        string               `json:"month"`
	Today        string               `json:"today"`
	Setting      model.PeriodSetting  `json:"setting"`
	Days         []CalendarDayMeta    `json:"days"`
	Period       PeriodSummary        `json:"period"`
	Cycles       []model.PeriodCycle  `json:"cycles"`
	Intimacy     []model.IntimacyLog  `json:"intimacy"`
	IntimacyStat IntimacyStats        `json:"intimacy_stats"`
	SpecialDates []model.SpecialDate  `json:"special_dates"`
	Occurrences  []CalendarOccurrence `json:"occurrences"`
	Reminders    []CalendarReminder   `json:"reminders"`
}

func parseDateStrict(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil || t.Format("2006-01-02") != raw {
		return time.Time{}, false
	}
	year := t.Year()
	if year < 1900 || year > 2100 {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func parseMonthStrict(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) != 7 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01", raw)
	if err != nil || t.Format("2006-01") != raw {
		return time.Time{}, false
	}
	if t.Year() < 1900 || t.Year() > 2100 {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func diffDaysUTC(later, earlier time.Time) int {
	return int(later.Sub(earlier) / (24 * time.Hour))
}

func computePeriodSummary(cycles []model.PeriodCycle, setting model.PeriodSetting, today time.Time) PeriodSummary {
	avgCycle := setting.DefaultCycleDays
	if avgCycle < 20 || avgCycle > 45 {
		avgCycle = 28
	}
	avgDuration := setting.DefaultDurationDays
	if avgDuration < 2 || avgDuration > 12 {
		avgDuration = 5
	}

	var intervals []int
	for i := 1; i < len(cycles); i++ {
		prev, ok1 := parseDateStrict(cycles[i-1].StartDate)
		curr, ok2 := parseDateStrict(cycles[i].StartDate)
		if !ok1 || !ok2 {
			continue
		}
		gap := diffDaysUTC(curr, prev)
		if gap >= 18 && gap <= 50 {
			intervals = append(intervals, gap)
		}
	}
	if len(intervals) > 6 {
		intervals = intervals[len(intervals)-6:]
	}
	if len(intervals) > 0 {
		sum := 0
		for _, v := range intervals {
			sum += v
		}
		avgCycle = int(math.Round(float64(sum) / float64(len(intervals))))
	}

	var durations []int
	for _, c := range cycles {
		if c.EndDate == "" {
			continue
		}
		s, ok1 := parseDateStrict(c.StartDate)
		e, ok2 := parseDateStrict(c.EndDate)
		if !ok1 || !ok2 {
			continue
		}
		d := diffDaysUTC(e, s) + 1
		if d >= 2 && d <= 14 {
			durations = append(durations, d)
		}
	}
	if len(durations) > 6 {
		durations = durations[len(durations)-6:]
	}
	if len(durations) > 0 {
		sum := 0
		for _, v := range durations {
			sum += v
		}
		avgDuration = int(math.Round(float64(sum) / float64(len(durations))))
	}

	summary := PeriodSummary{
		AvgCycleDays:     avgCycle,
		AvgDurationDays:  avgDuration,
		BasedOnCycles:    len(intervals),
		PredictedWindows: []DateSpan{},
		ActualWindows:    []PeriodSpan{},
	}

	for _, c := range cycles {
		s, ok := parseDateStrict(c.StartDate)
		if !ok {
			continue
		}
		endStr := c.EndDate
		ongoing := false
		if endStr == "" {
			elapsed := diffDaysUTC(today, s)
			if elapsed >= 0 && elapsed < 14 {
				ongoing = true
				projectedEnd := s.AddDate(0, 0, avgDuration-1)
				if today.After(projectedEnd) {
					projectedEnd = today
				}
				endStr = projectedEnd.Format("2006-01-02")
			} else {
				endStr = s.AddDate(0, 0, avgDuration-1).Format("2006-01-02")
			}
		}
		summary.ActualWindows = append(summary.ActualWindows, PeriodSpan{
			ID:        c.ID,
			StartDate: c.StartDate,
			EndDate:   endStr,
			Ongoing:   ongoing,
			FlowLevel: c.FlowLevel,
			PainLevel: c.PainLevel,
			Note:      c.Note,
		})
	}

	if len(cycles) == 0 {
		return summary
	}

	last := cycles[len(cycles)-1]
	lastStart, ok := parseDateStrict(last.StartDate)
	if !ok {
		return summary
	}
	summary.LastStartDate = last.StartDate
	if last.EndDate == "" {
		elapsed := diffDaysUTC(today, lastStart)
		if elapsed >= 0 && elapsed < 14 {
			summary.Ongoing = true
			summary.OngoingCycleID = last.ID
			summary.OngoingStartDate = last.StartDate
			summary.OngoingDayNumber = elapsed + 1
		}
	}

	// Project the next 4 cycles from the latest recorded start date.
	// If the user hasn't logged for multiple months, step forward until the window isn't more than 7 days in the past.
	step := 1
	for step < 24 {
		cand := lastStart.AddDate(0, 0, step*avgCycle)
		if diffDaysUTC(cand, today) >= -7 {
			break
		}
		step++
	}
	for k := 0; k < 4; k++ {
		pStart := lastStart.AddDate(0, 0, (step+k)*avgCycle)
		pEnd := pStart.AddDate(0, 0, avgDuration-1)
		span := DateSpan{
			StartDate: pStart.Format("2006-01-02"),
			EndDate:   pEnd.Format("2006-01-02"),
		}
		summary.PredictedWindows = append(summary.PredictedWindows, span)
		if k == 0 {
			summary.PredictedStart = span.StartDate
			summary.PredictedEnd = span.EndDate
			days := diffDaysUTC(pStart, today)
			summary.DaysUntilNext = &days
		}
	}
	return summary
}

func resolveSpecialDateOccurrencesForYear(specials []model.SpecialDate, showBuiltIn bool, solarYear int) []CalendarOccurrence {
	var out []CalendarOccurrence
	for _, item := range specials {
		var dates []time.Time
		if item.CalendarType == "lunar" {
			dates = LunarOccurrencesInSolarYear(solarYear, item.Month, item.Day)
		} else {
			d := createClampedSolarDate(solarYear, item.Month, item.Day)
			dates = []time.Time{d}
		}
		for _, d := range dates {
			badge := ""
			if item.StartYear > 0 && solarYear >= item.StartYear {
				diff := solarYear - item.StartYear
				if item.Kind == "birthday" {
					if diff == 0 {
						badge = "出生"
					} else {
						badge = fmt.Sprintf("%d 岁", diff)
					}
				} else if item.Kind == "anniversary" {
					if diff == 0 {
						badge = "起始日"
					} else {
						badge = fmt.Sprintf("第 %d 周年", diff)
					}
				}
			}
			out = append(out, CalendarOccurrence{
				Key:          fmt.Sprintf("special-%d-%s", item.ID, d.Format("2006-01-02")),
				SourceID:     item.ID,
				BuiltIn:      false,
				Date:         d.Format("2006-01-02"),
				Title:        item.Title,
				BadgeLabel:   badge,
				Kind:         item.Kind,
				CalendarType: item.CalendarType,
				Note:         item.Note,
			})
		}
	}
	if showBuiltIn {
		for _, h := range BuiltInHolidaysForSolarYear(solarYear) {
			kind := "holiday"
			if h.Category == "couple" {
				kind = "couple"
			}
			out = append(out, CalendarOccurrence{
				Key:          fmt.Sprintf("builtin-%s-%s", h.Date, h.Title),
				BuiltIn:      true,
				Date:         h.Date,
				Title:        h.Title,
				Kind:         kind,
				CalendarType: "solar",
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		if out[i].BuiltIn != out[j].BuiltIn {
			return !out[i].BuiltIn
		}
		return out[i].Title < out[j].Title
	})
	return out
}

func createClampedSolarDate(year, month, day int) time.Time {
	if month < 1 {
		month = 1
	} else if month > 12 {
		month = 12
	}
	// Last day of month: day 0 of month+1
	lastDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	if day < 1 {
		day = 1
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func buildUpcomingReminders(summary PeriodSummary, setting model.PeriodSetting, specials []model.SpecialDate, today time.Time, horizonDays int) []CalendarReminder {
	reminders := []CalendarReminder{}

	// 1. Discreet menstrual cycle reminder (never exposes explicit sensitive words on home screen)
	if !summary.Ongoing && summary.DaysUntilNext != nil {
		days := *summary.DaysUntilNext
		if days >= 0 && days <= setting.RemindAdvanceDays {
			sub := fmt.Sprintf("预计 %d 天后进入周期（%s）", days, summary.PredictedStart[5:])
			if days == 0 {
				sub = "预计今日进入周期，注意备好温水与用品"
			}
			reminders = append(reminders, CalendarReminder{
				Key:       "period-upcoming-" + summary.PredictedStart,
				Kind:      "period",
				Date:      summary.PredictedStart,
				DaysUntil: days,
				Title:     "贴心周期提醒",
				Subtitle:  sub,
			})
		} else if days < 0 && days >= -7 {
			reminders = append(reminders, CalendarReminder{
				Key:       "period-delayed-" + summary.PredictedStart,
				Kind:      "period",
				Date:      summary.PredictedStart,
				DaysUntil: days,
				Title:     "贴心周期提醒",
				Subtitle:  fmt.Sprintf("预计周期已推迟 %d 天，可在日历记录最新日期", -days),
			})
		}
	}

	// 2. Special dates & couple festivals across [today.Year(), today.Year()+1]
	years := []int{today.Year()}
	if today.AddDate(0, 0, 14).Year() > today.Year() {
		years = append(years, today.Year()+1)
	}
	advanceByID := map[uint]int{}
	for _, s := range specials {
		advanceByID[s.ID] = s.RemindAdvanceDays
	}

	for _, yr := range years {
		occs := resolveSpecialDateOccurrencesForYear(specials, setting.ShowBuiltInHolidays, yr)
		for _, occ := range occs {
			d, ok := parseDateStrict(occ.Date)
			if !ok {
				continue
			}
			days := diffDaysUTC(d, today)
			if days < 0 {
				continue
			}
			window := horizonDays
			if !occ.BuiltIn {
				if adv := advanceByID[occ.SourceID]; adv > window {
					window = adv
				}
			} else if occ.Kind != "couple" && occ.Title != "春节" && occ.Title != "中秋节" && occ.Title != "除夕" {
				// Minor public holidays don't clutter reminders unless within 3 days
				if window > 3 {
					window = 3
				}
			}
			if days > window {
				continue
			}
			whenLabel := fmt.Sprintf("%d 天后 · %s", days, occ.Date[5:])
			if days == 0 {
				whenLabel = "今天"
			} else if days == 1 {
				whenLabel = "明天 · " + occ.Date[5:]
			}
			if occ.BadgeLabel != "" {
				whenLabel += " · " + occ.BadgeLabel
			}
			reminders = append(reminders, CalendarReminder{
				Key:       occ.Key,
				Kind:      occ.Kind,
				Date:      occ.Date,
				DaysUntil: days,
				Title:     occ.Title,
				Subtitle:  whenLabel,
			})
		}
	}

	sort.Slice(reminders, func(i, j int) bool {
		if reminders[i].DaysUntil != reminders[j].DaysUntil {
			return reminders[i].DaysUntil < reminders[j].DaysUntil
		}
		return reminders[i].Key < reminders[j].Key
	})
	return reminders
}

func (s *LifeCalendarService) MonthView(ctx context.Context, userID uint, monthRaw, todayRaw string) (CalendarMonthView, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if parsed, ok := parseDateStrict(todayRaw); ok {
		today = parsed
	}
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	if monthRaw != "" {
		parsedMonth, ok := parseMonthStrict(monthRaw)
		if !ok {
			return CalendarMonthView{}, ErrCalendarInput
		}
		monthStart = parsedMonth
	}
	monthEnd := monthStart.AddDate(0, 1, -1)

	// Cover the 6-week calendar grid padding (+/- 7 days around the month)
	gridStart := monthStart.AddDate(0, 0, -7)
	gridEnd := monthEnd.AddDate(0, 0, 14)

	setting, err := s.repo.GetOrInitSetting(ctx, userID)
	if err != nil {
		return CalendarMonthView{}, err
	}
	cycles, err := s.repo.ListPeriods(ctx, userID)
	if err != nil {
		return CalendarMonthView{}, err
	}
	specials, err := s.repo.ListSpecialDates(ctx, userID)
	if err != nil {
		return CalendarMonthView{}, err
	}

	yearStart := fmt.Sprintf("%04d-01-01", monthStart.Year())
	yearEnd := fmt.Sprintf("%04d-12-31", monthStart.Year())
	rangeFrom := gridStart.Format("2006-01-02")
	if yearStart < rangeFrom {
		rangeFrom = yearStart
	}
	rangeTo := gridEnd.Format("2006-01-02")
	if yearEnd > rangeTo {
		rangeTo = yearEnd
	}
	intimacyRows, err := s.repo.ListIntimacyRange(ctx, userID, rangeFrom, rangeTo)
	if err != nil {
		return CalendarMonthView{}, err
	}
	latestIntimacy, err := s.repo.LatestIntimacyBeforeOrOn(ctx, userID, today.Format("2006-01-02"))
	if err != nil {
		return CalendarMonthView{}, err
	}

	monthPrefix := monthStart.Format("2006-01")
	yearPrefix := fmt.Sprintf("%04d-", monthStart.Year())
	gridIntimacy := []model.IntimacyLog{}
	stats := IntimacyStats{}
	for _, row := range intimacyRows {
		if strings.HasPrefix(row.OccurredOn, yearPrefix) {
			stats.YearCount += row.Count
		}
		if strings.HasPrefix(row.OccurredOn, monthPrefix) {
			stats.MonthCount += row.Count
		}
		if row.OccurredOn >= gridStart.Format("2006-01-02") && row.OccurredOn <= gridEnd.Format("2006-01-02") {
			gridIntimacy = append(gridIntimacy, row)
		}
	}
	if latestIntimacy != nil {
		if lastDate, ok := parseDateStrict(latestIntimacy.OccurredOn); ok {
			d := diffDaysUTC(today, lastDate)
			stats.DaysSinceLast = &d
			stats.LastDate = latestIntimacy.OccurredOn
		}
	}

	var days []CalendarDayMeta
	for cur := gridStart; !cur.After(gridEnd); cur = cur.AddDate(0, 0, 1) {
		lunarLabel := ""
		if ld, ok := SolarToLunar(cur.Year(), int(cur.Month()), cur.Day()); ok {
			if ld.Day == 1 {
				lunarLabel = ld.MonthLabel
			} else {
				lunarLabel = ld.DayLabel
			}
		}
		days = append(days, CalendarDayMeta{
			Date:       cur.Format("2006-01-02"),
			LunarLabel: lunarLabel,
		})
	}

	yearsMap := map[int]bool{gridStart.Year(): true, monthStart.Year(): true, gridEnd.Year(): true}
	allOccurrences := []CalendarOccurrence{}
	for yr := range yearsMap {
		for _, occ := range resolveSpecialDateOccurrencesForYear(specials, setting.ShowBuiltInHolidays, yr) {
			if occ.Date >= gridStart.Format("2006-01-02") && occ.Date <= gridEnd.Format("2006-01-02") {
				allOccurrences = append(allOccurrences, occ)
			}
		}
	}
	sort.Slice(allOccurrences, func(i, j int) bool {
		if allOccurrences[i].Date != allOccurrences[j].Date {
			return allOccurrences[i].Date < allOccurrences[j].Date
		}
		return !allOccurrences[i].BuiltIn && allOccurrences[j].BuiltIn
	})

	periodSummary := computePeriodSummary(cycles, setting, today)
	reminders := buildUpcomingReminders(periodSummary, setting, specials, today, 7)

	// Return newest-first cycles list for history editing convenience
	cyclesDesc := make([]model.PeriodCycle, len(cycles))
	for i := range cycles {
		cyclesDesc[i] = cycles[len(cycles)-1-i]
	}

	return CalendarMonthView{
		Month:        monthPrefix,
		Today:        today.Format("2006-01-02"),
		Setting:      setting,
		Days:         days,
		Period:       periodSummary,
		Cycles:       cyclesDesc,
		Intimacy:     gridIntimacy,
		IntimacyStat: stats,
		SpecialDates: specials,
		Occurrences:  allOccurrences,
		Reminders:    reminders,
	}, nil
}

func (s *LifeCalendarService) Reminders(ctx context.Context, userID uint, todayRaw string) ([]CalendarReminder, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if parsed, ok := parseDateStrict(todayRaw); ok {
		today = parsed
	}
	setting, err := s.repo.GetOrInitSetting(ctx, userID)
	if err != nil {
		return nil, err
	}
	cycles, err := s.repo.ListPeriods(ctx, userID)
	if err != nil {
		return nil, err
	}
	specials, err := s.repo.ListSpecialDates(ctx, userID)
	if err != nil {
		return nil, err
	}
	summary := computePeriodSummary(cycles, setting, today)
	return buildUpcomingReminders(summary, setting, specials, today, 7), nil
}

type PeriodSettingInput struct {
	DefaultCycleDays    int  `json:"default_cycle_days"`
	DefaultDurationDays int  `json:"default_duration_days"`
	RemindAdvanceDays   int  `json:"remind_advance_days"`
	ShowBuiltInHolidays bool `json:"show_built_in_holidays"`
}

func (s *LifeCalendarService) UpdateSetting(ctx context.Context, userID uint, input PeriodSettingInput) (model.PeriodSetting, error) {
	if input.DefaultCycleDays < 20 || input.DefaultCycleDays > 45 ||
		input.DefaultDurationDays < 2 || input.DefaultDurationDays > 12 ||
		input.RemindAdvanceDays < 0 || input.RemindAdvanceDays > 14 {
		return model.PeriodSetting{}, ErrCalendarInput
	}
	setting, err := s.repo.GetOrInitSetting(ctx, userID)
	if err != nil {
		return model.PeriodSetting{}, err
	}
	setting.DefaultCycleDays = input.DefaultCycleDays
	setting.DefaultDurationDays = input.DefaultDurationDays
	setting.RemindAdvanceDays = input.RemindAdvanceDays
	setting.ShowBuiltInHolidays = input.ShowBuiltInHolidays
	if err := s.repo.SaveSetting(ctx, &setting); err != nil {
		return model.PeriodSetting{}, err
	}
	return setting, nil
}

type PeriodInput struct {
	Action    string `json:"action"` // optional quick action: "start" | "end"
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	FlowLevel string `json:"flow_level"`
	PainLevel string `json:"pain_level"`
	Note      string `json:"note"`
}

func validFlowLevel(v string) bool {
	return v == "" || v == "light" || v == "normal" || v == "heavy"
}

func validPainLevel(v string) bool {
	return v == "" || v == "none" || v == "mild" || v == "moderate" || v == "severe"
}

func (s *LifeCalendarService) RecordPeriod(ctx context.Context, userID uint, input PeriodInput) (model.PeriodCycle, error) {
	note := strings.TrimSpace(input.Note)
	if len([]rune(note)) > 500 || !validFlowLevel(input.FlowLevel) || !validPainLevel(input.PainLevel) {
		return model.PeriodCycle{}, ErrCalendarInput
	}

	if input.Action == "start" {
		start, ok := parseDateStrict(input.StartDate)
		if !ok {
			return model.PeriodCycle{}, ErrCalendarInput
		}
		if existing, err := s.repo.GetPeriodByStart(ctx, userID, input.StartDate); err == nil {
			if input.FlowLevel != "" {
				existing.FlowLevel = input.FlowLevel
			}
			if input.PainLevel != "" {
				existing.PainLevel = input.PainLevel
			}
			if note != "" {
				existing.Note = note
			}
			if err := s.repo.SavePeriod(ctx, &existing); err != nil {
				return model.PeriodCycle{}, err
			}
			return existing, nil
		}
		// Auto-close any stale unclosed cycle started earlier than start
		setting, _ := s.repo.GetOrInitSetting(ctx, userID)
		cycles, _ := s.repo.ListPeriods(ctx, userID)
		for i := range cycles {
			if cycles[i].EndDate == "" && cycles[i].StartDate < input.StartDate {
				if prevStart, ok := parseDateStrict(cycles[i].StartDate); ok {
					dur := setting.DefaultDurationDays
					if dur < 2 {
						dur = 5
					}
					autoEnd := prevStart.AddDate(0, 0, dur-1)
					if !autoEnd.Before(start) {
						autoEnd = start.AddDate(0, 0, -1)
					}
					cycles[i].EndDate = autoEnd.Format("2006-01-02")
					_ = s.repo.SavePeriod(ctx, &cycles[i])
				}
			}
		}
		row := model.PeriodCycle{
			UserID:    userID,
			StartDate: input.StartDate,
			EndDate:   "",
			FlowLevel: input.FlowLevel,
			PainLevel: input.PainLevel,
			Note:      note,
		}
		if err := s.repo.CreatePeriod(ctx, &row); err != nil {
			return model.PeriodCycle{}, err
		}
		return row, nil
	}

	if input.Action == "end" {
		endDateRaw := input.EndDate
		if endDateRaw == "" {
			endDateRaw = input.StartDate
		}
		endT, ok := parseDateStrict(endDateRaw)
		if !ok {
			return model.PeriodCycle{}, ErrCalendarInput
		}
		cycles, err := s.repo.ListPeriods(ctx, userID)
		if err != nil {
			return model.PeriodCycle{}, err
		}
		for i := len(cycles) - 1; i >= 0; i-- {
			sT, ok := parseDateStrict(cycles[i].StartDate)
			if !ok || sT.After(endT) {
				continue
			}
			if diffDaysUTC(endT, sT) <= 16 {
				cycles[i].EndDate = endDateRaw
				if err := s.repo.SavePeriod(ctx, &cycles[i]); err != nil {
					return model.PeriodCycle{}, err
				}
				return cycles[i], nil
			}
			break
		}
		setting, _ := s.repo.GetOrInitSetting(ctx, userID)
		dur := setting.DefaultDurationDays
		if dur < 2 {
			dur = 5
		}
		row := model.PeriodCycle{
			UserID:    userID,
			StartDate: endT.AddDate(0, 0, -(dur - 1)).Format("2006-01-02"),
			EndDate:   endDateRaw,
			Note:      note,
		}
		if err := s.repo.CreatePeriod(ctx, &row); err != nil {
			return model.PeriodCycle{}, err
		}
		return row, nil
	}

	startT, ok := parseDateStrict(input.StartDate)
	if !ok {
		return model.PeriodCycle{}, ErrCalendarInput
	}
	endRaw := strings.TrimSpace(input.EndDate)
	if endRaw != "" {
		endT, ok := parseDateStrict(endRaw)
		if !ok || endT.Before(startT) || diffDaysUTC(endT, startT) > 30 {
			return model.PeriodCycle{}, ErrCalendarInput
		}
	}
	if existing, err := s.repo.GetPeriodByStart(ctx, userID, input.StartDate); err == nil {
		existing.EndDate = endRaw
		existing.FlowLevel = input.FlowLevel
		existing.PainLevel = input.PainLevel
		existing.Note = note
		if err := s.repo.SavePeriod(ctx, &existing); err != nil {
			return model.PeriodCycle{}, err
		}
		return existing, nil
	}
	row := model.PeriodCycle{
		UserID:    userID,
		StartDate: input.StartDate,
		EndDate:   endRaw,
		FlowLevel: input.FlowLevel,
		PainLevel: input.PainLevel,
		Note:      note,
	}
	if err := s.repo.CreatePeriod(ctx, &row); err != nil {
		return model.PeriodCycle{}, err
	}
	return row, nil
}

func (s *LifeCalendarService) UpdatePeriod(ctx context.Context, userID, id uint, input PeriodInput) (model.PeriodCycle, error) {
	row, err := s.repo.GetPeriod(ctx, userID, id)
	if errors.Is(err, repository.ErrCalendarNotFound) {
		return model.PeriodCycle{}, ErrCalendarNotFound
	}
	if err != nil {
		return model.PeriodCycle{}, err
	}
	startT, ok := parseDateStrict(input.StartDate)
	if !ok || !validFlowLevel(input.FlowLevel) || !validPainLevel(input.PainLevel) {
		return model.PeriodCycle{}, ErrCalendarInput
	}
	note := strings.TrimSpace(input.Note)
	if len([]rune(note)) > 500 {
		return model.PeriodCycle{}, ErrCalendarInput
	}
	endRaw := strings.TrimSpace(input.EndDate)
	if endRaw != "" {
		endT, ok := parseDateStrict(endRaw)
		if !ok || endT.Before(startT) || diffDaysUTC(endT, startT) > 30 {
			return model.PeriodCycle{}, ErrCalendarInput
		}
	}
	row.StartDate = input.StartDate
	row.EndDate = endRaw
	row.FlowLevel = input.FlowLevel
	row.PainLevel = input.PainLevel
	row.Note = note
	if err := s.repo.SavePeriod(ctx, &row); err != nil {
		return model.PeriodCycle{}, err
	}
	return row, nil
}

func (s *LifeCalendarService) DeletePeriod(ctx context.Context, userID, id uint) error {
	err := s.repo.DeletePeriod(ctx, userID, id)
	if errors.Is(err, repository.ErrCalendarNotFound) {
		return ErrCalendarNotFound
	}
	return err
}

type IntimacyInput struct {
	Date       string  `json:"date"`
	Delta      int     `json:"delta"` // +1 / -1 quick step
	Count      *int    `json:"count"` // explicit override when non-nil
	Protection *string `json:"protection"`
	Note       *string `json:"note"`
}

func validProtection(v string) bool {
	return v == "" || v == "condom" || v == "pill" || v == "none" || v == "other"
}

func (s *LifeCalendarService) RecordIntimacy(ctx context.Context, userID uint, input IntimacyInput) (*model.IntimacyLog, error) {
	if _, ok := parseDateStrict(input.Date); !ok {
		return nil, ErrCalendarInput
	}
	existing, err := s.repo.GetIntimacyByDate(ctx, userID, input.Date)
	if err != nil {
		return nil, err
	}
	nextCount := 0
	if existing != nil {
		nextCount = existing.Count
	}
	if input.Count != nil {
		nextCount = *input.Count
	} else if input.Delta != 0 {
		nextCount += input.Delta
	} else if existing == nil {
		nextCount = 1
	}
	if nextCount < 0 || nextCount > 20 {
		return nil, ErrCalendarInput
	}
	if nextCount == 0 {
		if err := s.repo.DeleteIntimacyByDate(ctx, userID, input.Date); err != nil {
			return nil, err
		}
		return nil, nil
	}

	row := model.IntimacyLog{
		UserID:     userID,
		OccurredOn: input.Date,
		Count:      nextCount,
	}
	if existing != nil {
		row = *existing
		row.Count = nextCount
	}
	if input.Protection != nil {
		p := strings.TrimSpace(*input.Protection)
		if !validProtection(p) {
			return nil, ErrCalendarInput
		}
		row.Protection = p
	}
	if input.Note != nil {
		n := strings.TrimSpace(*input.Note)
		if len([]rune(n)) > 500 {
			return nil, ErrCalendarInput
		}
		row.Note = n
	}
	if err := s.repo.SaveIntimacy(ctx, &row); err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *LifeCalendarService) DeleteIntimacy(ctx context.Context, userID uint, date string) error {
	if _, ok := parseDateStrict(date); !ok {
		return ErrCalendarInput
	}
	return s.repo.DeleteIntimacyByDate(ctx, userID, date)
}

type SpecialDateInput struct {
	Title             string `json:"title"`
	Kind              string `json:"kind"`
	CalendarType      string `json:"calendar_type"`
	Month             int    `json:"month"`
	Day               int    `json:"day"`
	StartYear         int    `json:"start_year"`
	RemindAdvanceDays int    `json:"remind_advance_days"`
	Note              string `json:"note"`
}

func validateSpecialDateInput(in SpecialDateInput) (SpecialDateInput, bool) {
	in.Title = strings.TrimSpace(in.Title)
	in.Note = strings.TrimSpace(in.Note)
	if in.Title == "" || len([]rune(in.Title)) > 80 || len([]rune(in.Note)) > 500 {
		return in, false
	}
	if in.Kind != "birthday" && in.Kind != "anniversary" && in.Kind != "holiday" {
		return in, false
	}
	if in.CalendarType != "solar" && in.CalendarType != "lunar" {
		return in, false
	}
	if in.Month < 1 || in.Month > 12 || in.Day < 1 {
		return in, false
	}
	if in.CalendarType == "lunar" && in.Day > 30 {
		return in, false
	}
	if in.CalendarType == "solar" && in.Day > 31 {
		return in, false
	}
	if in.StartYear != 0 && (in.StartYear < 1900 || in.StartYear > 2100) {
		return in, false
	}
	if in.RemindAdvanceDays < 0 || in.RemindAdvanceDays > 30 {
		return in, false
	}
	return in, true
}

func (s *LifeCalendarService) CreateSpecialDate(ctx context.Context, userID uint, input SpecialDateInput) (model.SpecialDate, error) {
	clean, ok := validateSpecialDateInput(input)
	if !ok {
		return model.SpecialDate{}, ErrCalendarInput
	}
	row := model.SpecialDate{
		UserID:            userID,
		Title:             clean.Title,
		Kind:              clean.Kind,
		CalendarType:      clean.CalendarType,
		Month:             clean.Month,
		Day:               clean.Day,
		StartYear:         clean.StartYear,
		RemindAdvanceDays: clean.RemindAdvanceDays,
		Note:              clean.Note,
	}
	if err := s.repo.CreateSpecialDate(ctx, &row); err != nil {
		return model.SpecialDate{}, err
	}
	return row, nil
}

func (s *LifeCalendarService) UpdateSpecialDate(ctx context.Context, userID, id uint, input SpecialDateInput) (model.SpecialDate, error) {
	clean, ok := validateSpecialDateInput(input)
	if !ok {
		return model.SpecialDate{}, ErrCalendarInput
	}
	row, err := s.repo.GetSpecialDate(ctx, userID, id)
	if errors.Is(err, repository.ErrCalendarNotFound) {
		return model.SpecialDate{}, ErrCalendarNotFound
	}
	if err != nil {
		return model.SpecialDate{}, err
	}
	row.Title = clean.Title
	row.Kind = clean.Kind
	row.CalendarType = clean.CalendarType
	row.Month = clean.Month
	row.Day = clean.Day
	row.StartYear = clean.StartYear
	row.RemindAdvanceDays = clean.RemindAdvanceDays
	row.Note = clean.Note
	if err := s.repo.SaveSpecialDate(ctx, &row); err != nil {
		return model.SpecialDate{}, err
	}
	return row, nil
}

func (s *LifeCalendarService) DeleteSpecialDate(ctx context.Context, userID, id uint) error {
	err := s.repo.DeleteSpecialDate(ctx, userID, id)
	if errors.Is(err, repository.ErrCalendarNotFound) {
		return ErrCalendarNotFound
	}
	return err
}

func escapeICalText(raw string) string {
	r := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\r\n", `\n`, "\n", `\n`)
	return r.Replace(raw)
}

// BuildICalFeed generates a discreet RFC 5545 iCalendar subscription stream containing ONLY
// predicted cycle reminders and special dates/holidays (intimacy data is strictly excluded).
func (s *LifeCalendarService) BuildICalFeed(ctx context.Context, userID uint, now time.Time) (string, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	setting, err := s.repo.GetOrInitSetting(ctx, userID)
	if err != nil {
		return "", err
	}
	cycles, err := s.repo.ListPeriods(ctx, userID)
	if err != nil {
		return "", err
	}
	specials, err := s.repo.ListSpecialDates(ctx, userID)
	if err != nil {
		return "", err
	}
	summary := computePeriodSummary(cycles, setting, today)
	stamp := now.UTC().Format("20060102T150405Z")

	var b strings.Builder
	writeLine := func(line string) {
		b.WriteString(line)
		b.WriteString("\r\n")
	}

	writeLine("BEGIN:VCALENDAR")
	writeLine("VERSION:2.0")
	writeLine("PRODID:-//LearnOS//Life Calendar//CN")
	writeLine("CALSCALE:GREGORIAN")
	writeLine("METHOD:PUBLISH")
	writeLine("X-WR-CALNAME:LifeOS 生活提醒")
	writeLine("REFRESH-INTERVAL;VALUE=DURATION:PT6H")
	writeLine("X-PUBLISHED-TTL:PT6H")

	writeEvent := func(uid, startYMD, endExclusiveYMD, title, desc string, advanceDays int) {
		writeLine("BEGIN:VEVENT")
		writeLine("UID:" + uid)
		writeLine("DTSTAMP:" + stamp)
		writeLine("DTSTART;VALUE=DATE:" + strings.ReplaceAll(startYMD, "-", ""))
		writeLine("DTEND;VALUE=DATE:" + strings.ReplaceAll(endExclusiveYMD, "-", ""))
		writeLine("SUMMARY:" + escapeICalText(title))
		if desc != "" {
			writeLine("DESCRIPTION:" + escapeICalText(desc))
		}
		if advanceDays > 0 {
			writeLine("BEGIN:VALARM")
			writeLine("ACTION:DISPLAY")
			writeLine("DESCRIPTION:" + escapeICalText(title))
			writeLine(fmt.Sprintf("TRIGGER:-P%dDT15H", advanceDays-1)) // 09:00 on (start - advanceDays)
			writeLine("END:VALARM")
		}
		writeLine("BEGIN:VALARM")
		writeLine("ACTION:DISPLAY")
		writeLine("DESCRIPTION:" + escapeICalText(title))
		writeLine("TRIGGER:PT9H") // 09:00 on the day itself
		writeLine("END:VALARM")
		writeLine("END:VEVENT")
	}

	for idx, win := range summary.PredictedWindows {
		sDate, ok := parseDateStrict(win.StartDate)
		if !ok {
			continue
		}
		nextDay := sDate.AddDate(0, 0, 1).Format("2006-01-02")
		uid := fmt.Sprintf("learnos-cycle-%d-%d-%s@local", userID, idx, win.StartDate)
		writeEvent(uid, win.StartDate, nextDay, "贴心周期提醒", "注意备好温水与日常关怀", setting.RemindAdvanceDays)
	}

	for _, yr := range []int{today.Year(), today.Year() + 1} {
		occs := resolveSpecialDateOccurrencesForYear(specials, setting.ShowBuiltInHolidays, yr)
		for _, occ := range occs {
			if occ.BuiltIn && occ.Kind != "couple" {
				continue
			}
			d, ok := parseDateStrict(occ.Date)
			if !ok {
				continue
			}
			nextDay := d.AddDate(0, 0, 1).Format("2006-01-02")
			title := occ.Title
			if occ.BadgeLabel != "" {
				title = fmt.Sprintf("%s（%s）", occ.Title, occ.BadgeLabel)
			}
			adv := 1
			if !occ.BuiltIn {
				for _, sp := range specials {
					if sp.ID == occ.SourceID {
						adv = sp.RemindAdvanceDays
						break
					}
				}
			}
			uid := fmt.Sprintf("learnos-date-%d-%s@local", userID, occ.Key)
			writeEvent(uid, occ.Date, nextDay, title, "", adv)
		}
	}

	writeLine("END:VCALENDAR")
	return b.String(), nil
}
