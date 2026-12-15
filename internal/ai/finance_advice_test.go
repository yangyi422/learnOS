package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFinanceAdviceDefaultMaxTokens(t *testing.T) {
	const content = `{"status":"on_track","headline":"平稳","suggested_daily_minor":"12918","items":[{"kind":"pace","title":"控制支出","detail":"每日复核"},{"kind":"upcoming","title":"预留费用","detail":"检查待扣款"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MaxTokens int `json:"max_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.MaxTokens < 8192 {
			t.Errorf("max_tokens = %d, want at least 8192", req.MaxTokens)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": content}}},
		}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer server.Close()

	p := NewDeepSeekProvider(server.Client(), server.URL, "test", "deepseek-reasoner", 5*time.Second)
	out, _, err := p.GenerateFinanceAdvice(context.Background(), FinanceAdviceRequest{RemainingDays: 3})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != "on_track" || out.Headline != "平稳" || out.SuggestedDailyMinor != "12918" || len(out.Items) != 2 {
		t.Fatalf("unexpected advice: %+v", out)
	}
}

func TestFinanceAdviceDecode(t *testing.T) {
	const item = `{"kind":"pace","title":"节奏","detail":"每日复核"}`
	const pair = item + "," + item
	const valid = `{"status":"on_track","headline":" 平稳 ","suggested_daily_minor":"12918","items":[` + pair + `]}`
	replace := func(old, new string) string { return strings.Replace(valid, old, new, 1) }
	for _, s := range []string{valid, "```json\n" + valid + "\n```", "```\n" + valid + "\n```",
		replace(`"12918"`, "12918"), replace("12918", "0012918"),
		replace(`"status"`, `"extra":true,"status"`),
		replace(`"kind"`, `"extra":{"nested":[1]},"kind"`),
	} {
		out, err := decodeFinanceAdvice(s)
		if err != nil || out.Headline != "平稳" || out.SuggestedDailyMinor != "12918" || len(out.Items) != 2 {
			t.Fatalf("%+v %v", out, err)
		}
	}
	if _, err := decodeFinanceAdvice(replace("平稳", strings.Repeat("好", 120))); err != nil {
		t.Fatal(err)
	}
	four := pair + "," + item + "," + strings.Replace(item, "pace", "category", 1)
	for input, count := range map[string]int{item: 1, four: 3} {
		out, err := decodeFinanceAdvice(replace(pair, input))
		if err != nil || len(out.Items) != count || out.Items[count-1].Kind != "pace" {
			t.Fatalf("expected first %d items, got %+v, %v", count, out, err)
		}
	}
	for name, s := range map[string]string{
		"status":           replace("on_track", "unknown"),
		"kind":             replace("pace", "other"),
		"negative":         replace("12918", "-1"),
		"decimal":          replace("12918", "1.5"),
		"plus":             replace("12918", "+1"),
		"empty":            replace("12918", ""),
		"overflow":         replace("12918", "9223372036854775808"),
		"negative number":  replace(`"12918"`, "-1"),
		"decimal number":   replace(`"12918"`, "12.5"),
		"overflow number":  replace(`"12918"`, "9223372036854775808"),
		"null":             replace(`"12918"`, "null"),
		"nondigits":        replace("12918", "abc"),
		"empty items":      replace(pair, ""),
		"invalid fourth":   replace(pair, pair+","+item+",{}"),
		"many":             replace(pair, four+","+item),
		"missing":          replace(`"headline":" 平稳 ",`, ""),
		"missing detail":   replace(`,"detail":"每日复核"`, ""),
		"title":            replace("节奏", " "),
		"detail":           replace("每日复核", " "),
		"headline":         replace("平稳", " "),
		"long":             replace("平稳", strings.Repeat("好", 121)),
		"multiple":         valid + valid,
		"array":            "[" + valid + "]",
		"trailing":         valid + "private data",
		"duplicate":        replace(`"kind"`, `"kind":"category","kind"`),
		"duplicate status": replace(`"status"`, `"status":"caution","status"`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeFinanceAdvice(s); err != ErrInvalidResponse {
				t.Fatalf("expected ErrInvalidResponse, got %v", err)
			}
		})
	}
}

func TestFinanceAdviceMock(t *testing.T) {
	target := int64(1200)
	r := FinanceAdviceRequest{CurrentExpenseMinor: 600, ElapsedDays: 6, RemainingDays: 3, HistoryMonths: []FinanceAdviceHistoryMonth{{ExpenseMinor: 900}, {ExpenseMinor: 1200}}}
	p := NewRuntimeProvider(&MockProvider{})
	check := func(daily, status string) {
		t.Helper()
		out, meta, err := p.GenerateFinanceAdvice(context.Background(), r)
		if err != nil || meta.Provider != "mock" || out.Status != status || out.SuggestedDailyMinor != daily || len(out.Items) != 3 {
			t.Fatalf("%+v %+v %v", out, meta, err)
		}
		data, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := decodeFinanceAdvice(string(data)); err != nil {
			t.Fatal(err)
		}
	}
	check("150", "on_track")
	r.EffectiveTargetMinor = &target
	check("200", "on_track")
	target = 500
	check("0", "over_budget")
	r.EffectiveTargetMinor = nil
	r.HistoryMonths = nil
	check("100", "on_track")
	r.RemainingDays = 0
	check("0", "on_track")
}

func TestFinanceAdviceNotConfigured(t *testing.T) {
	for _, p := range []FinanceAdviceProvider{NewRuntimeProvider(nil), &DeepSeekProvider{}} {
		if _, _, err := p.GenerateFinanceAdvice(context.Background(), FinanceAdviceRequest{}); err != ErrNotConfigured {
			t.Fatal(err)
		}
	}
}
