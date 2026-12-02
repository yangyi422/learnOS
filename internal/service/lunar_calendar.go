package service

import "time"

// ICU-verified Chinese lunar calendar table for 1900..2100 (inclusive).
// Bit layout per uint32 entry:
//   - bits 17..23: cnyOffset (days from Jan 1 to Lunar Month 1 Day 1)
//   - bit 16:      leapBig (1 if leap month has 30 days, 0 if 29 days)
//   - bits 4..15:  12-bit regular month mask (bit 15 = month 1 ... bit 4 = month 12; 1 = 30 days, 0 = 29 days)
//   - bits 0..3:   leapMonth (0 = none, 1..12 = leap month index)
var lunarCalendarTable = [201]uint32{
	0x03c4bd8, 0x0624ae0, 0x04ca570, 0x03854d5, 0x05cd260, 0x044d950, 0x0316554, 0x05656a0, 0x0409ad0, 0x02a55d2,
	0x0504ae0, 0x03aa5b6, 0x060a4d0, 0x048d250, 0x033d255, 0x058b540, 0x042d6a0, 0x02d8da3, 0x05295b0, 0x03f4977,
	0x0644970, 0x04ca4b0, 0x037b0b6, 0x05c6a50, 0x0466d40, 0x02fab54, 0x0562b60, 0x0409570, 0x02c52f2, 0x0504970,
	0x03a6566, 0x05ed4a0, 0x048ea50, 0x0336a95, 0x0585ad0, 0x0442b60, 0x02f86e3, 0x05292e0, 0x03dc8d7, 0x062c950,
	0x04cd4a0, 0x035d8a6, 0x05ab550, 0x04656a0, 0x031a5b4, 0x05625d0, 0x04092d0, 0x02ad2b2, 0x050a950, 0x038b557,
	0x05e6ca0, 0x048b550, 0x0355355, 0x0584db0, 0x04425b0, 0x02f8573, 0x05452b0, 0x03ca9a8, 0x060e950, 0x04c6aa0,
	0x036aea6, 0x05aab50, 0x0464b60, 0x030aae4, 0x056a570, 0x0405260, 0x028f263, 0x04ed950, 0x03a5b57, 0x05e56a0,
	0x04896d0, 0x0344dd5, 0x05a4ad0, 0x042a4d0, 0x02cd4d4, 0x052d250, 0x03cd558, 0x060b540, 0x04ab6a0, 0x03795a6,
	0x05c95b0, 0x04649b0, 0x030a974, 0x056a4b0, 0x040b27a, 0x0646a50, 0x04e6d40, 0x039ad47, 0x05eab60, 0x0489570,
	0x0344af5, 0x05a4970, 0x04464b0, 0x02c74a3, 0x050ea50, 0x03c6b58, 0x0625ac0, 0x04aab60, 0x03696e5, 0x05c92e0,
	0x046c960, 0x02ed954, 0x054d4a0, 0x03eda50, 0x02a7552, 0x04e56a0, 0x038abb7, 0x06025d0, 0x04a92d0, 0x032cab5,
	0x058a950, 0x042b4a0, 0x02cbca4, 0x050ad50, 0x03c55d9, 0x0624ba0, 0x04ca5b0, 0x0375176, 0x05c5270, 0x046a930,
	0x0307954, 0x0546aa0, 0x03ead50, 0x02a5b52, 0x0504b60, 0x038a6e6, 0x05ea4f0, 0x04a5260, 0x032ea65, 0x056d520,
	0x040daa0, 0x02c76a3, 0x05296d0, 0x03c4afb, 0x0624ad0, 0x04ca4d0, 0x037d0b6, 0x05ad250, 0x044d520, 0x02edd45,
	0x054b5a0, 0x03e56d0, 0x02a55b2, 0x05049b0, 0x03aa577, 0x05ea4b0, 0x048aa50, 0x033b255, 0x0586d20, 0x040ada0,
	0x02d4b63, 0x0529370, 0x03e49f8, 0x0624970, 0x04c64b0, 0x03768a6, 0x05aea50, 0x0446b20, 0x02fa6c4, 0x054aae0,
	0x04092e0, 0x028d2e3, 0x04ec960, 0x038d557, 0x05ed4a0, 0x046da50, 0x0325d55, 0x05856a0, 0x042a6d0, 0x02c55d4,
	0x05292d0, 0x03ca9b8, 0x062a950, 0x04ab4a0, 0x034b6a6, 0x05aad50, 0x04655a0, 0x02eaba4, 0x054a5b0, 0x04052b0,
	0x02ab273, 0x04e6930, 0x0387337, 0x05e6aa0, 0x048ad50, 0x0334b55, 0x0584b60, 0x042a570, 0x02e54e4, 0x050d160,
	0x03ae968, 0x060d520, 0x04adaa0, 0x0356aa6, 0x05a56d0, 0x0464ae0, 0x030a9d4, 0x054a2d0, 0x03ed150, 0x028f252,
	0x04ed520,
}

var lunarMonthNames = [12]string{"正月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "冬月", "腊月"}
var lunarDayNames = [30]string{
	"初一", "初二", "初三", "初四", "初五", "初六", "初七", "初八", "初九", "初十",
	"十一", "十二", "十三", "十四", "十五", "十六", "十七", "十八", "十九", "二十",
	"廿一", "廿二", "廿三", "廿四", "廿五", "廿六", "廿七", "廿八", "廿九", "三十",
}

type LunarDate struct {
	Year       int    `json:"year"`
	Month      int    `json:"month"`
	Day        int    `json:"day"`
	IsLeap     bool   `json:"is_leap"`
	MonthLabel string `json:"month_label"`
	DayLabel   string `json:"day_label"`
}

func lunarNewYearUTC(lunarYear int) (time.Time, bool) {
	if lunarYear < 1900 || lunarYear > 2100 {
		return time.Time{}, false
	}
	offset := int(lunarCalendarTable[lunarYear-1900] >> 17)
	return time.Date(lunarYear, time.January, 1+offset, 0, 0, 0, 0, time.UTC), true
}

func lunarRegularMonthDays(lunarYear, month int) int {
	code := lunarCalendarTable[lunarYear-1900]
	if ((code >> uint(16-month)) & 1) == 1 {
		return 30
	}
	return 29
}

func lunarLeapMonth(lunarYear int) int {
	return int(lunarCalendarTable[lunarYear-1900] & 0xf)
}

func lunarLeapMonthDays(lunarYear int) int {
	code := lunarCalendarTable[lunarYear-1900]
	if (code & 0xf) == 0 {
		return 0
	}
	if ((code >> 16) & 1) == 1 {
		return 30
	}
	return 29
}

func formatLunarLabels(month, day int, isLeap bool) (string, string) {
	mLabel := ""
	if month >= 1 && month <= 12 {
		mLabel = lunarMonthNames[month-1]
		if isLeap {
			mLabel = "闰" + mLabel
		}
	}
	dLabel := ""
	if day >= 1 && day <= 30 {
		dLabel = lunarDayNames[day-1]
	}
	return mLabel, dLabel
}

func SolarToLunar(year, month, day int) (LunarDate, bool) {
	if year < 1900 || year > 2100 {
		return LunarDate{}, false
	}
	target := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	ly := year
	cny, ok := lunarNewYearUTC(ly)
	if !ok {
		return LunarDate{}, false
	}
	if target.Before(cny) {
		ly--
		cny, ok = lunarNewYearUTC(ly)
		if !ok {
			return LunarDate{}, false
		}
	}
	offset := int(target.Sub(cny) / (24 * time.Hour))
	leap := lunarLeapMonth(ly)
	for m := 1; m <= 12; m++ {
		regDays := lunarRegularMonthDays(ly, m)
		if offset < regDays {
			mLabel, dLabel := formatLunarLabels(m, offset+1, false)
			return LunarDate{Year: ly, Month: m, Day: offset + 1, IsLeap: false, MonthLabel: mLabel, DayLabel: dLabel}, true
		}
		offset -= regDays
		if leap == m {
			lDays := lunarLeapMonthDays(ly)
			if offset < lDays {
				mLabel, dLabel := formatLunarLabels(m, offset+1, true)
				return LunarDate{Year: ly, Month: m, Day: offset + 1, IsLeap: true, MonthLabel: mLabel, DayLabel: dLabel}, true
			}
			offset -= lDays
		}
	}
	return LunarDate{}, false
}

// LunarToSolar converts a non-leap lunar date in lunarYear to its UTC Gregorian date.
// If lunarDay is 30 in a 29-day lunar month, it clamps to 29 so annual lunar birthdays never skip a year.
func LunarToSolar(lunarYear, lunarMonth, lunarDay int) (time.Time, bool) {
	if lunarYear < 1900 || lunarYear > 2100 || lunarMonth < 1 || lunarMonth > 12 || lunarDay < 1 || lunarDay > 30 {
		return time.Time{}, false
	}
	cny, ok := lunarNewYearUTC(lunarYear)
	if !ok {
		return time.Time{}, false
	}
	offset := 0
	leap := lunarLeapMonth(lunarYear)
	for m := 1; m < lunarMonth; m++ {
		offset += lunarRegularMonthDays(lunarYear, m)
		if leap == m {
			offset += lunarLeapMonthDays(lunarYear)
		}
	}
	maxDay := lunarRegularMonthDays(lunarYear, lunarMonth)
	day := lunarDay
	if day > maxDay {
		day = maxDay
	}
	offset += day - 1
	return cny.AddDate(0, 0, offset), true
}

// LunarOccurrencesInSolarYear finds all Gregorian dates in solarYear matching (lunarMonth, lunarDay).
func LunarOccurrencesInSolarYear(solarYear, lunarMonth, lunarDay int) []time.Time {
	var results []time.Time
	for _, ly := range []int{solarYear - 1, solarYear} {
		if d, ok := LunarToSolar(ly, lunarMonth, lunarDay); ok && d.Year() == solarYear {
			results = append(results, d)
		}
	}
	return results
}

type BuiltInHoliday struct {
	Date     string `json:"date"`
	Title    string `json:"title"`
	Category string `json:"category"` // "festival" | "couple"
}

func BuiltInHolidaysForSolarYear(solarYear int) []BuiltInHoliday {
	var list []BuiltInHoliday
	addSolar := func(month, day int, title, category string) {
		d := time.Date(solarYear, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		list = append(list, BuiltInHoliday{Date: d.Format("2006-01-02"), Title: title, Category: category})
	}
	addLunar := func(lunarMonth, lunarDay int, title, category string) {
		for _, d := range LunarOccurrencesInSolarYear(solarYear, lunarMonth, lunarDay) {
			list = append(list, BuiltInHoliday{Date: d.Format("2006-01-02"), Title: title, Category: category})
		}
	}

	addSolar(1, 1, "元旦", "festival")
	addSolar(2, 14, "情人节", "couple")
	addSolar(3, 8, "女神节", "festival")
	addSolar(5, 1, "劳动节", "festival")
	addSolar(5, 20, "520", "couple")
	addSolar(6, 1, "儿童节", "festival")
	addSolar(10, 1, "国庆节", "festival")
	addSolar(12, 24, "平安夜", "festival")
	addSolar(12, 25, "圣诞节", "festival")

	addLunar(1, 1, "春节", "festival")
	addLunar(1, 15, "元宵节", "festival")
	addLunar(5, 5, "端午节", "festival")
	addLunar(7, 7, "七夕", "couple")
	addLunar(8, 15, "中秋节", "festival")
	addLunar(9, 9, "重阳节", "festival")

	// 除夕 is the day immediately before Lunar New Year of solarYear (or solarYear+1 if falls in late Dec).
	for _, cnyYear := range []int{solarYear, solarYear + 1} {
		if cny, ok := lunarNewYearUTC(cnyYear); ok {
			eve := cny.AddDate(0, 0, -1)
			if eve.Year() == solarYear {
				list = append(list, BuiltInHoliday{Date: eve.Format("2006-01-02"), Title: "除夕", Category: "festival"})
			}
		}
	}
	return list
}
