package service

import (
	"context"
	"errors"
	"learnos/internal/model"
	"learnos/internal/repository"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrValueItemInput = errors.New("invalid value item input")
var valueMinorPattern = regexp.MustCompile(`^\d{1,12}$`)
var ValueItemCategories = []string{"未分类", "电子产品", "交通工具", "家用电器", "生活用品", "其他"}

type ValueItemService struct {
	repo *repository.ValueItemRepository
}

func NewValueItemService(repo *repository.ValueItemRepository) *ValueItemService {
	return &ValueItemService{repo}
}

type ValueItemInput struct {
	Name               string `json:"name"`
	Category           string `json:"category"`
	PurchasePriceMinor string `json:"purchase_price_minor"`
	PurchaseDate       string `json:"purchase_date"`
	Icon               string `json:"icon"`
	Note               string `json:"note"`
	Version            uint   `json:"version"`
	ExpectedLifetime   *int   `json:"expected_lifetime"`
}
type ValueProjection struct {
	Years          int    `json:"years"`
	Date           string `json:"date"`
	UsedDays       int64  `json:"used_days"`
	DailyCostMinor string `json:"daily_cost_minor"`
}
type ValueItemView struct {
	model.ValueItem
	UsedDays             int64             `json:"used_days"`
	DailyCostMinor       string            `json:"daily_cost_minor"`
	Projections          []ValueProjection `json:"projections"`
	ExpectedDays         *int64            `json:"expected_days"`
	TargetDailyCostMinor *string           `json:"target_daily_cost_minor"`
	ProgressPercent      *int64            `json:"progress_percent"`
	LegacyStatusBaseline bool              `json:"legacy_status_baseline"`
}
type ValueItemStatistics struct {
	ActiveCount         int                       `json:"active_count"`
	TotalPurchaseMinor  string                    `json:"total_purchase_minor"`
	TotalDailyCostMinor string                    `json:"total_daily_cost_minor"`
	Categories          []ValueCategoryStatistics `json:"categories"`
}
type ValueCategoryStatistics struct {
	Name           string `json:"name"`
	Count          int    `json:"count"`
	PurchaseMinor  string `json:"purchase_minor"`
	DailyCostMinor string `json:"daily_cost_minor"`
}
type ValueItemPage struct {
	Items    []ValueItemView `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}
type ValueItemFilter struct {
	Search, Category, Sort, Order string
	Page, PageSize                int
}

// Treat date-only values as calendar labels, using UTC only to count days.
// The browser supplies its local date on every request, including mutations.
func ValueItemDate(raw string) (time.Time, error) {
	if raw == "" {
		raw = time.Now().Format("2006-01-02")
	}
	d, e := time.Parse("2006-01-02", raw)
	if e != nil || d.Year() < 1900 || d.Year() > 9996 {
		return time.Time{}, ErrValueItemInput
	}
	return d, nil
}
func valueUsedDays(purchase string, today time.Time) int64 {
	d, _ := time.Parse("2006-01-02", purchase)
	// Unix day arithmetic also supports purchases older than time.Duration range.
	days := (today.Unix()-d.Unix())/86400 + 1
	if days < 1 {
		return 1
	}
	return days
}
func valueCost(price, days int64) *big.Rat {
	return new(big.Rat).SetFrac(big.NewInt(price), big.NewInt(days))
}

// Round once at the response boundary, half up, in minor units.
func valueRound(r *big.Rat) string {
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(r.Num(), r.Denom(), rem)
	if rem.Lsh(rem, 1).Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	return q.String()
}
func valueView(row model.ValueItem, today time.Time) ValueItemView {
	days := valueEffectiveDays(row, today)
	v := ValueItemView{ValueItem: row, UsedDays: days, DailyCostMinor: valueRound(valueCost(row.PurchasePriceMinor, days)), Projections: []ValueProjection{}}
	if v.Events == nil {
		v.Events = []model.ValueItemEvent{}
	}
	v.LegacyStatusBaseline = valueLegacyBaseline(row)
	if row.ExpectedLifetime != nil {
		purchase, _ := time.Parse("2006-01-02", row.PurchaseDate)
		// A lifetime runs up to (but excludes) the clamped anniversary.
		n := (valueAnniversary(purchase, *row.ExpectedLifetime).Unix() - purchase.Unix()) / 86400
		cost := valueRound(valueCost(row.PurchasePriceMinor, n))
		progress := days * 100 / n
		v.ExpectedDays = &n
		v.TargetDailyCostMinor = &cost
		v.ProgressPercent = &progress
	}
	for y := 1; y <= 3; y++ {
		// Clamp leap-day anniversaries to the last day of February.
		last := time.Date(today.Year()+y, today.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		day := today.Day()
		if day > last {
			day = last
		}
		future := time.Date(today.Year()+y, today.Month(), day, 0, 0, 0, 0, time.UTC)
		n := days + (future.Unix()-today.Unix())/86400
		v.Projections = append(v.Projections, ValueProjection{y, future.Format("2006-01-02"), n, valueRound(valueCost(row.PurchasePriceMinor, n))})
	}
	return v
}
func (s *ValueItemService) Save(ctx context.Context, user, id uint, in ValueItemInput, today time.Time) (ValueItemView, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Category = strings.TrimSpace(in.Category)
	in.Icon = strings.TrimSpace(in.Icon)
	if in.Category == "" {
		in.Category = "未分类"
	}
	if in.Icon == "" {
		in.Icon = "📦"
	}
	date, e := time.Parse("2006-01-02", in.PurchaseDate)
	if e != nil || date.Year() < 1900 || date.After(today) || in.Name == "" || utf8.RuneCountInString(in.Name) > 100 || utf8.RuneCountInString(in.Category) > 40 || utf8.RuneCountInString(in.Icon) > 16 || utf8.RuneCountInString(in.Note) > 4000 || !valueMinorPattern.MatchString(in.PurchasePriceMinor) {
		return ValueItemView{}, ErrValueItemInput
	}
	price, e := strconv.ParseInt(in.PurchasePriceMinor, 10, 64)
	if e != nil || (in.ExpectedLifetime != nil && (*in.ExpectedLifetime < 1 || *in.ExpectedLifetime > 100 || date.Year()+*in.ExpectedLifetime > 9999)) {
		return ValueItemView{}, ErrValueItemInput
	}
	row := model.ValueItem{UserID: user, Name: in.Name, Category: in.Category, PurchasePriceMinor: price, PurchaseDate: in.PurchaseDate, Icon: in.Icon, Note: in.Note, Status: "active"}
	row.ExpectedLifetime = in.ExpectedLifetime
	if id != 0 {
		previous, err := s.repo.Get(ctx, user, id)
		if err != nil {
			return ValueItemView{}, err
		}
		if in.Version == 0 {
			return ValueItemView{}, ErrValueItemInput
		}
		row.ID = id
		row.Version = in.Version
		row.Status = previous.Status
		for _, event := range previous.Events {
			if event.Type != "purchase" && in.PurchaseDate > event.OccurredOn {
				return ValueItemView{}, ErrValueItemInput
			}
		}
	}
	row, e = s.repo.Save(ctx, row)
	return valueView(row, today), e
}
func (s *ValueItemService) Get(ctx context.Context, user, id uint, today time.Time) (ValueItemView, error) {
	row, e := s.repo.Get(ctx, user, id)
	if e != nil {
		return ValueItemView{}, e
	}
	return valueView(row, today), nil
}
func (s *ValueItemService) Delete(ctx context.Context, user, id, version uint) error {
	if version == 0 {
		return ErrValueItemInput
	}
	if _, e := s.repo.Get(ctx, user, id); e != nil {
		return e
	}
	return s.repo.Delete(ctx, user, id, version)
}
func (s *ValueItemService) List(ctx context.Context, user uint, f ValueItemFilter, today time.Time) (ValueItemPage, error) {
	if f.Sort == "" {
		f.Sort = "purchase_date"
	}
	if f.Order == "" {
		f.Order = "desc"
	}
	if f.Page < 1 || f.Page > 1000000 || f.PageSize < 1 || f.PageSize > 100 || len(f.Search) > 400 || len(f.Category) > 160 || (f.Order != "asc" && f.Order != "desc") {
		return ValueItemPage{}, ErrValueItemInput
	}
	switch f.Sort {
	case "purchase_date", "purchase_price", "daily_cost", "used_days":
	default:
		return ValueItemPage{}, ErrValueItemInput
	}
	rows, e := s.repo.List(ctx, user)
	if e != nil {
		return ValueItemPage{}, e
	}
	items := []ValueItemView{}
	for _, row := range rows {
		if f.Category != "" && row.Category != f.Category {
			continue
		}
		if !strings.Contains(strings.ToLower(row.Name), strings.ToLower(strings.TrimSpace(f.Search))) {
			continue
		}
		items = append(items, valueView(row, today))
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		cmp := 0
		switch f.Sort {
		case "purchase_date":
			cmp = strings.Compare(a.PurchaseDate, b.PurchaseDate)
		case "purchase_price":
			cmp = big.NewInt(a.PurchasePriceMinor).Cmp(big.NewInt(b.PurchasePriceMinor))
		case "daily_cost":
			cmp = valueCost(a.PurchasePriceMinor, a.UsedDays).Cmp(valueCost(b.PurchasePriceMinor, b.UsedDays))
		case "used_days":
			cmp = big.NewInt(a.UsedDays).Cmp(big.NewInt(b.UsedDays))
		}
		if cmp == 0 {
			return a.ID > b.ID
		}
		if f.Order == "asc" {
			return cmp < 0
		}
		return cmp > 0
	})
	total := len(items)
	start := (f.Page - 1) * f.PageSize
	if start > total {
		start = total
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return ValueItemPage{items[start:end], total, f.Page, f.PageSize}, nil
}
func (s *ValueItemService) Statistics(ctx context.Context, user uint, today time.Time) (ValueItemStatistics, error) {
	rows, e := s.repo.List(ctx, user)
	if e != nil {
		return ValueItemStatistics{}, e
	}
	type aggregate struct {
		count    int
		purchase *big.Int
		daily    *big.Rat
	}
	groups := map[string]*aggregate{}
	names := append([]string{}, ValueItemCategories...)
	for _, row := range rows {
		if _, ok := groups[row.Category]; !ok {
			groups[row.Category] = &aggregate{purchase: new(big.Int), daily: new(big.Rat)}
			found := false
			for _, n := range names {
				if n == row.Category {
					found = true
				}
			}
			if !found {
				names = append(names, row.Category)
			}
		}
	}
	result := ValueItemStatistics{TotalPurchaseMinor: "0", TotalDailyCostMinor: "0", Categories: []ValueCategoryStatistics{}}
	purchase := new(big.Int)
	daily := new(big.Rat)
	for _, row := range rows {
		if row.Status != "active" {
			continue
		}
		result.ActiveCount++
		p := big.NewInt(row.PurchasePriceMinor)
		d := valueCost(row.PurchasePriceMinor, valueEffectiveDays(row, today))
		purchase.Add(purchase, p)
		daily.Add(daily, d)
		g := groups[row.Category]
		g.count++
		g.purchase.Add(g.purchase, p)
		g.daily.Add(g.daily, d)
	}
	for _, name := range names {
		g := groups[name]
		if g == nil {
			g = &aggregate{purchase: new(big.Int), daily: new(big.Rat)}
		}
		result.Categories = append(result.Categories, ValueCategoryStatistics{name, g.count, g.purchase.String(), valueRound(g.daily)})
	}
	result.TotalPurchaseMinor = purchase.String()
	result.TotalDailyCostMinor = valueRound(daily)
	return result, nil
}
