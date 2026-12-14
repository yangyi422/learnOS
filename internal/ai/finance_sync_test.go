package ai

import (
	"errors"
	"testing"
)

func TestFinanceSyncDecode(t *testing.T) {
	const body = `{"kind":" 支出 ","category":" 餐饮 ","amount":"28.50","confidence":" HIGH ","currency":"cny","tags":[" #午餐 ","午餐",""]}`
	for _, input := range []string{body, "\n```JSON\r\n" + body + "\r\n```\n", "```\n" + body + "\n```"} {
		d, err := decodeFinanceSync(input)
		if err != nil || d.Kind != "支出" || d.Category != "餐饮" || d.Amount != "28.50" || d.Confidence != "high" || d.Currency != "CNY" || len(d.Tags) != 1 || d.Tags[0] != "午餐" {
			t.Fatal(d, err)
		}
	}
	for _, bad := range []string{"", "{", "{}", "null", "[]", body + body, "```json\n" + body, `{"amount":true}`, `{"note":14}`, `{"amount":"1","amount":"2"}`, `{"kind":"购物"}`, `{"confidence":"sure"}`, `{"tags":[null]}`, `{"unknown":true}`} {
		if _, err := decodeFinanceSync(bad); !errors.Is(err, ErrInvalidResponse) {
			t.Errorf("invalid JSON accepted: %q", bad)
		}
	}
	// Partial drafts are retained for review, never promoted to high confidence.
	for _, partial := range []string{`{"kind":"收入","amount":"2","confidence":"high"}`, `{"kind":"转账","confidence":"high"}`, `{"amount":"2","confidence":"high"}`, `{"amount":"2","kind":"转账"}`} {
		d, err := decodeFinanceSync(partial)
		if err != nil || d.Confidence != "low" || d.Currency != "CNY" {
			t.Fatal(d, err)
		}
	}
}

func TestFinanceSyncMock(t *testing.T) {
	mock := NewMockProvider()
	for _, p := range []FinanceSyncParserProvider{mock, NewRuntimeProvider(mock)} {
		d, meta, err := p.ParseFinanceSync(t.Context(), FinanceSyncParseRequest{SourceText: "sample"})
		if err != nil || meta.Provider != "mock" || meta.RawResponse != "" || d.Confidence != "low" || d.UnclearReason == "" {
			t.Fatal("unsafe mock result", err)
		}
	}
}

func TestFinanceSyncDecodeVariants(t *testing.T) {
	for raw, want := range map[string]string{"14.5": "14.5", "14": "14", "14.00": "14.00", `" ￥ 14.00 ¥ "`: "14.00"} {
		d, err := decodeFinanceSync(`{"kind":"支出","extra":{"a":[1]},"category":"餐饮","amount":` + raw + `,"note":null,"account":null,"tags":null,"confidence":"high"}`)
		if err != nil || d.Amount != want || d.Note != "" || d.Account != "" || d.Tags == nil || len(d.Tags) != 0 || d.Confidence != "high" {
			t.Errorf("amount %s: %+v, %v", raw, d, err)
		}
	}
}
