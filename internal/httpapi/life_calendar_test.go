package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/crypto/bcrypt"

	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestLunarCalendarAndHolidays(t *testing.T) {
	// 2025-01-29 is Lunar 2025-01-01 (Spring Festival)
	ld, ok := service.SolarToLunar(2025, 1, 29)
	if !ok || ld.Year != 2025 || ld.Month != 1 || ld.Day != 1 || ld.IsLeap {
		t.Fatalf("unexpected 2025 CNY lunar date: %+v (%v)", ld, ok)
	}
	// 2026-02-17 is Lunar 2026-01-01 (Spring Festival)
	ld26, ok := service.SolarToLunar(2026, 2, 17)
	if !ok || ld26.Year != 2026 || ld26.Month != 1 || ld26.Day != 1 {
		t.Fatalf("unexpected 2026 CNY lunar date: %+v (%v)", ld26, ok)
	}
	// Qixi 2026 (Lunar 7/7) -> 2026-08-19
	qixi := service.LunarOccurrencesInSolarYear(2026, 7, 7)
	if len(qixi) != 1 || qixi[0].Format("2006-01-02") != "2026-08-19" {
		t.Fatalf("unexpected 2026 Qixi solar date: %v", qixi)
	}
}

func TestLifeCalendarPeriodsIntimacyDatesAndICalPrivacy(t *testing.T) {
	f := newCaptureAPIFixture(t)
	if err := f.db.AutoMigrate(&model.Session{}, &model.PeriodCycle{}, &model.PeriodSetting{}, &model.IntimacyLog{}, &model.SpecialDate{}); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture-login"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&model.User{}).Where("id = ?", 1).Update("password_hash", string(hash)).Error; err != nil {
		t.Fatal(err)
	}
	users := service.NewUserService(repository.NewUserRepository(f.db))
	session, _, err := users.Login(ctx, "owner", "fixture-login")
	if err != nil {
		t.Fatal(err)
	}
	calService := service.NewLifeCalendarService(repository.NewLifeCalendarRepository(f.db))
	h := &Handler{lifeCalendar: calService, apiTokens: f.tokens}
	router := NewRouter(config.Config{Environment: "production"}, h, fstest.MapFS{}, users)

	authed := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		var reader *strings.Reader
		if body != "" {
			reader = strings.NewReader(body)
		} else {
			reader = strings.NewReader("")
		}
		req := httptest.NewRequest(method, "https://life.example"+path, reader)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: session})
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		return res
	}

	// An empty calendar still returns date metadata and JSON arrays for record lists.
	if res := authed("PUT", "/api/v1/life/calendar/settings", `{"default_cycle_days":28,"default_duration_days":5,"remind_advance_days":3,"show_built_in_holidays":false}`); res.Code != http.StatusOK {
		t.Fatalf("disable built-in holidays: %d %s", res.Code, res.Body)
	}
	emptyMonth := authed("GET", "/api/v1/life/calendar?month=2026-12&today=2026-12-02", "")
	if emptyMonth.Code != http.StatusOK {
		t.Fatalf("read empty calendar: %d %s", emptyMonth.Code, emptyMonth.Body)
	}
	var emptyPayload struct {
		Data service.CalendarMonthView `json:"data"`
	}
	if err := json.Unmarshal(emptyMonth.Body.Bytes(), &emptyPayload); err != nil {
		t.Fatal(err)
	}
	emptyView := emptyPayload.Data
	if len(emptyView.Days) < 31 || emptyView.Cycles == nil || emptyView.SpecialDates == nil ||
		emptyView.Intimacy == nil || emptyView.Occurrences == nil || emptyView.Reminders == nil ||
		len(emptyView.Cycles)+len(emptyView.SpecialDates)+len(emptyView.Intimacy)+len(emptyView.Occurrences)+len(emptyView.Reminders) != 0 {
		t.Fatalf("empty calendar must contain date metadata and empty arrays: %s", emptyMonth.Body)
	}
	emptyReminders := authed("GET", "/api/v1/life/calendar/reminders?today=2026-12-02", "")
	if emptyReminders.Code != http.StatusOK || !strings.Contains(emptyReminders.Body.String(), `"data":[]`) {
		t.Fatalf("empty reminders must be an empty array: %d %s", emptyReminders.Code, emptyReminders.Body)
	}

	// 1. Record two historical cycles (30-day interval, 5-day duration) -> next predicted on +30 days
	if res := authed("POST", "/api/v1/life/calendar/periods", `{"start_date":"2026-10-01","end_date":"2026-10-05","pain_level":"mild"}`); res.Code != 200 {
		t.Fatalf("create cycle 1 failed: %d %s", res.Code, res.Body)
	}
	if res := authed("POST", "/api/v1/life/calendar/periods", `{"start_date":"2026-10-31","end_date":"2026-11-04","flow_level":"normal"}`); res.Code != 200 {
		t.Fatalf("create cycle 2 failed: %d %s", res.Code, res.Body)
	}
	// Predicted next start: 2026-10-31 + 30d = 2026-11-30!

	// 2. Record intimacy (+1 twice on 2026-11-15, then -1 -> count=1, with private note)
	if res := authed("POST", "/api/v1/life/calendar/intimacy", `{"date":"2026-11-15","delta":1,"protection":"condom","note":"绝对私密备注XYZ"}`); res.Code != 200 {
		t.Fatalf("intimacy +1 failed: %d %s", res.Code, res.Body)
	}
	if res := authed("POST", "/api/v1/life/calendar/intimacy", `{"date":"2026-11-15","delta":1}`); res.Code != 200 {
		t.Fatalf("intimacy +1 second failed: %d %s", res.Code, res.Body)
	}
	if res := authed("POST", "/api/v1/life/calendar/intimacy", `{"date":"2026-11-15","delta":-1}`); res.Code != 200 {
		t.Fatalf("intimacy -1 failed: %d %s", res.Code, res.Body)
	}

	// 3. Create a lunar birthday & a solar anniversary
	if res := authed("POST", "/api/v1/life/calendar/dates", `{"title":"宝贝生日","kind":"birthday","calendar_type":"solar","month":11,"day":29,"start_year":2000,"remind_advance_days":3}`); res.Code != 201 {
		t.Fatalf("create special date failed: %d %s", res.Code, res.Body)
	}

	// 4. Query month view on 2026-11-28 (2 days before predicted period 2026-11-30, 1 day before birthday 2026-11-29)
	monthRes := authed("GET", "/api/v1/life/calendar?month=2026-11&today=2026-11-28", "")
	if monthRes.Code != 200 {
		t.Fatalf("month view failed: %d %s", monthRes.Code, monthRes.Body)
	}
	var payload struct {
		Data service.CalendarMonthView `json:"data"`
	}
	if err := json.Unmarshal(monthRes.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.Period.AvgCycleDays != 30 || payload.Data.Period.PredictedStart != "2026-11-30" {
		t.Fatalf("unexpected period prediction: %+v", payload.Data.Period)
	}
	if payload.Data.IntimacyStat.MonthCount != 1 || payload.Data.IntimacyStat.DaysSinceLast == nil || *payload.Data.IntimacyStat.DaysSinceLast != 13 {
		t.Fatalf("unexpected intimacy stats: %+v", payload.Data.IntimacyStat)
	}
	// Verify discreet reminder copy (uses "贴心周期提醒" and never exposes intimacy note)
	remRes := authed("GET", "/api/v1/life/calendar/reminders?today=2026-11-28", "")
	if remRes.Code != 200 || !strings.Contains(remRes.Body.String(), "贴心周期提醒") || !strings.Contains(remRes.Body.String(), "宝贝生日") || strings.Contains(remRes.Body.String(), "绝对私密备注XYZ") {
		t.Fatalf("unexpected reminders response: %d %s", remRes.Code, remRes.Body)
	}

	// 5. Mint calendar:ical token and verify .ics output & strict privacy exclusion
	tokRes := authed("POST", "/api/v1/api-tokens", `{"scope":"calendar:ical","name":"iPhone 日历"}`)
	if tokRes.Code != 201 {
		t.Fatalf("mint calendar token failed: %d %s", tokRes.Code, tokRes.Body)
	}
	var createdTok struct {
		Data service.CreatedAPIToken `json:"data"`
	}
	if err := json.Unmarshal(tokRes.Body.Bytes(), &createdTok); err != nil {
		t.Fatal(err)
	}

	// Wrong scope token must be rejected with 401
	captureTok, err := f.tokens.Create(ctx, 1, "capture", 1)
	if err != nil {
		t.Fatal(err)
	}
	badReq := httptest.NewRequest("GET", "https://life.example/api/v1/life/calendar/ical/"+captureTok.Token+"/calendar.ics", nil)
	badRes := httptest.NewRecorder()
	router.ServeHTTP(badRes, badReq)
	if badRes.Code != 401 {
		t.Fatalf("expected 401 for wrong token scope, got %d", badRes.Code)
	}

	icalReq := httptest.NewRequest("GET", "https://life.example/api/v1/life/calendar/ical/"+createdTok.Data.Token+"/calendar.ics", nil)
	icalRes := httptest.NewRecorder()
	router.ServeHTTP(icalRes, icalReq)
	if icalRes.Code != 200 || !strings.HasPrefix(icalRes.Header().Get("Content-Type"), "text/calendar") {
		t.Fatalf("ical failed: %d %s", icalRes.Code, icalRes.Header().Get("Content-Type"))
	}
	ics := icalRes.Body.String()
	if !strings.Contains(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "SUMMARY:贴心周期提醒") || !strings.Contains(ics, "宝贝生日") {
		t.Fatalf("ical missing expected discreet events: %s", ics)
	}
	if strings.Contains(ics, "绝对私密备注XYZ") || strings.Contains(ics, "condom") {
		t.Fatalf("ical leaked intimacy data: %s", ics)
	}
}
