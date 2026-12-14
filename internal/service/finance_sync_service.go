package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"learnos/internal/ai"
	"learnos/internal/model"
	"learnos/internal/repository"
	"regexp"
	"strings"
	"time"
)

type FinanceSyncInput struct {
	SourceText     string `json:"source_text"`
	LedgerName     string `json:"ledger_name"`
	CapturedAt     string `json:"captured_at"`
	IdempotencyKey string `json:"idempotency_key"`
}

type FinanceSyncConfigInput struct {
	DefaultLedgerName string `json:"default_ledger_name"`
	RulesText         string `json:"rules_text"`
}

type FinanceSyncConfigView struct {
	DefaultLedgerName string                         `json:"default_ledger_name"`
	RulesText         string                         `json:"rules_text"`
	UpdatedAt         time.Time                      `json:"updated_at"`
	KnownCategories   []ai.FinanceSyncCategoryOption `json:"known_categories"`
}

type FinanceSyncResult struct {
	Record       model.FinanceSyncRecord `json:"record"`
	Deduplicated bool                    `json:"deduplicated"`
	Message      string                  `json:"message"`
}

type FinanceSyncPage struct {
	Items            []model.FinanceSyncRecord `json:"items"`
	Total            int64                     `json:"total"`
	NeedsReviewCount int64                     `json:"needs_review_count"`
	Page             int                       `json:"page"`
	PageSize         int                       `json:"page_size"`
}

type FinanceSyncCorrection struct {
	LedgerName  string   `json:"ledger_name"`
	Kind        string   `json:"kind"`
	Amount      string   `json:"amount"`
	Currency    string   `json:"currency"`
	OccurredAt  string   `json:"occurred_at"`
	Category    string   `json:"category"`
	Subcategory string   `json:"subcategory"`
	Account     string   `json:"account"`
	Note        string   `json:"note"`
	Tags        []string `json:"tags"`
}

type FinanceSyncService struct {
	repo   *repository.FinanceRepository
	parser ai.FinanceSyncParserProvider
}

func NewFinanceSyncService(repo *repository.FinanceRepository, parser ai.FinanceSyncParserProvider) *FinanceSyncService {
	return &FinanceSyncService{repo: repo, parser: parser}
}

func validLedger(name string) bool { return len(name) <= 120 && !strings.ContainsRune(name, 0) }

func (s *FinanceSyncService) UpdateConfig(ctx context.Context, user uint, input FinanceSyncConfigInput) (FinanceSyncConfigView, error) {
	name := strings.TrimSpace(input.DefaultLedgerName)
	if !validLedger(name) || len(input.RulesText) > 32768 {
		return FinanceSyncConfigView{}, ErrFinanceInput
	}
	if err := s.repo.SaveSyncConfig(ctx, model.FinanceSyncConfig{UserID: user, DefaultLedgerName: name, RulesText: input.RulesText}); err != nil {
		return FinanceSyncConfigView{}, err
	}
	return s.GetConfig(ctx, user)
}

func categoryOptions(pairs []repository.FinanceCategoryPair) []ai.FinanceSyncCategoryOption {
	opts := make([]ai.FinanceSyncCategoryOption, 0, len(pairs))
	for _, p := range pairs {
		opts = append(opts, ai.FinanceSyncCategoryOption(p))
	}
	return opts
}

func (s *FinanceSyncService) GetConfig(ctx context.Context, user uint) (FinanceSyncConfigView, error) {
	c, err := s.repo.SyncConfig(ctx, user)
	if err != nil {
		return FinanceSyncConfigView{}, err
	}
	_, cats, err := s.repo.SyncTarget(ctx, user, c.DefaultLedgerName)
	return FinanceSyncConfigView{c.DefaultLedgerName, c.RulesText, c.UpdatedAt, categoryOptions(cats)}, err
}

var syncCurrency = regexp.MustCompile("^[A-Z]{3}$")

func validLocalTime(v string) bool {
	canonical, err := financeTime(v)
	return err == nil && canonical == v
}

func syncRow(d *ai.FinanceSyncParseResult) (*model.FinanceTransaction, error) {
	d.Category = strings.TrimSpace(d.Category)
	d.Subcategory = strings.TrimSpace(d.Subcategory)
	if d.Currency == "" {
		d.Currency = "CNY"
	}
	kind := map[string]string{"支出": "expense", "收入": "income", "转账": "transfer"}[d.Kind]
	minor, err := FinanceMoney(d.Amount)
	if err != nil || minor == 0 || kind == "" || !validLocalTime(d.OccurredAt) || !syncCurrency.MatchString(d.Currency) || (kind != "transfer" && d.Category == "") {
		return nil, ErrFinanceInput
	}
	id := "sync_" + rand.Text()
	tags := financeTags(strings.Join(d.Tags, "#"))
	raw := map[string]string{"来源": "iOS快捷指令"}
	for _, key := range FinanceHeaders {
		raw[key] = ""
	}
	raw["ID"], raw["时间"], raw["类型"], raw["金额"], raw["币种"] = id, d.OccurredAt, d.Kind, d.Amount, d.Currency
	raw["分类"], raw["二级分类"], raw["账户1"], raw["备注"], raw["标签"] = d.Category, d.Subcategory, d.Account, d.Note, strings.Join(tags, "#")
	for _, v := range raw {
		if len(v) > 65536 || strings.ContainsRune(v, 0) {
			return nil, ErrFinanceInput
		}
	}
	data, _ := json.Marshal(raw)
	tagData, _ := json.Marshal(tags)
	return &model.FinanceTransaction{ExternalID: id, OccurredAt: d.OccurredAt, Kind: kind, AmountMinor: minor, Currency: d.Currency, Category: d.Category, Subcategory: d.Subcategory, Note: d.Note, TagsJSON: string(tagData), RawJSON: string(data), ContentHash: hashFinance(data)}, nil
}

func syncResponse(a model.FinanceSyncRecord, duplicate bool) FinanceSyncResult {
	msg := "已暂存待核对：" + a.ErrorMessage
	if duplicate {
		msg = "已接收过该账单，未重复入账"
	} else if a.Status == model.FinanceSyncAutoRecorded {
		var d ai.FinanceSyncParseResult
		_ = json.Unmarshal([]byte(a.ParsedJSON), &d)
		minor, _ := FinanceMoney(d.Amount)
		if d.Kind == "支出" {
			minor = -minor
		}
		sign := ""
		if minor < 0 {
			sign = "-"
			minor = -minor
		}
		label := d.Category
		if label == "" {
			label = d.Kind
		}
		if d.Subcategory != "" {
			label += "/" + d.Subcategory
		}
		msg = fmt.Sprintf("已自动记账：%s %s%d.%02d %s", label, sign, minor/100, minor%100, d.Currency)
	}
	return FinanceSyncResult{a, duplicate, msg}
}

func (s *FinanceSyncService) Sync(ctx context.Context, user uint, in FinanceSyncInput) (FinanceSyncResult, error) {
	var empty FinanceSyncResult
	name := strings.TrimSpace(in.LedgerName)
	if strings.TrimSpace(in.SourceText) == "" || len(in.SourceText) > 16<<10 || !validLedger(name) || len(in.IdempotencyKey) > 200 || len(in.CapturedAt) > 64 {
		return empty, ErrFinanceInput
	}
	a := model.FinanceSyncRecord{UserID: user, SourceText: in.SourceText, SourceHash: hashFinance([]byte(strings.Join(strings.Fields(in.SourceText), " "))), IdempotencyKey: strings.TrimSpace(in.IdempotencyKey), CapturedAt: in.CapturedAt, Status: model.FinanceSyncNeedsReview}
	prior, err := s.repo.SyncDuplicate(ctx, a)
	if err != nil {
		return empty, err
	}
	if prior.ID != 0 {
		return syncResponse(prior, true), nil
	}
	if a.CapturedAt == "" {
		a.CapturedAt = time.Now().Format(time.DateTime)
	}
	c, err := s.repo.SyncConfig(ctx, user)
	if err != nil {
		return empty, err
	}
	if name == "" {
		name = c.DefaultLedgerName
	}
	l, cats, err := s.repo.SyncTarget(ctx, user, name)
	if err != nil {
		return empty, err
	}
	if name == "" {
		name = l.Name
	}
	if name == "" {
		name = "默认账本"
	}
	a.LedgerID, a.LedgerName = l.ID, name
	var d ai.FinanceSyncParseResult
	err = ai.ErrNotConfigured
	if s.parser != nil {
		d, err = s.parse(ctx, ai.FinanceSyncParseRequest{SourceText: a.SourceText, CapturedAt: a.CapturedAt, LedgerName: name, KnownCategories: categoryOptions(cats), RulesText: c.RulesText})
	}
	var row *model.FinanceTransaction
	if err != nil {
		switch {
		case errors.Is(err, ai.ErrNotConfigured):
			a.ErrorMessage = "未配置 AI 模型，请先在系统设置中配置"
		case errors.Is(err, ai.ErrTimeout):
			a.ErrorMessage = "AI 请求超时，请稍后重试或人工核对"
		case errors.Is(err, ai.ErrRateLimited):
			a.ErrorMessage = "AI 请求频率受限，请稍后重试"
		case errors.Is(err, ai.ErrInvalidResponse), errors.Is(err, ai.ErrEmptyContent):
			a.ErrorMessage = "AI 返回格式异常，请人工核对"
		default:
			a.ErrorMessage = "AI 解析失败，请人工核对"
		}
		data, _ := json.Marshal(d)
		a.ParsedJSON = string(data)
		a.UnclearReason = d.UnclearReason
	} else {
		if d.OccurredAt == "" {
			d.OccurredAt = a.CapturedAt
		}
		switch d.Confidence {
		case "high", "medium", "low":
			a.Confidence = d.Confidence
		}
		a.UnclearReason = d.UnclearReason
		candidate, e := syncRow(&d)
		data, _ := json.Marshal(d)
		a.ParsedJSON = string(data)
		switch {
		case e != nil || !validLocalTime(a.CapturedAt) || !validLedger(name):
			a.ErrorMessage = "请检查账单字段"
		case a.Confidence != "high" || d.UnclearReason != "":
			a.ErrorMessage = "账单信息存在疑问"
		default:
			a.Status = model.FinanceSyncAutoRecorded
			row = candidate
		}
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	saved, dup, err := s.repo.SaveSync(saveCtx, a, row)
	if err != nil && row != nil {
		// SaveSync rolled back the ledger write. Preserve the draft if storage is still available.
		a.Status = model.FinanceSyncNeedsReview
		a.ErrorMessage = "入账未完成，请核对"
		saved, dup, err = s.repo.SaveSync(saveCtx, a, nil)
	}
	if err != nil {
		return empty, err
	}
	return syncResponse(saved, dup), nil
}

func (s *FinanceSyncService) ListRecords(ctx context.Context, user uint, status string, page, size int) (FinanceSyncPage, error) {
	out := FinanceSyncPage{Page: page, PageSize: size}
	switch status {
	case "all", model.FinanceSyncNeedsReview, model.FinanceSyncAutoRecorded, model.FinanceSyncConfirmed, model.FinanceSyncIgnored:
	default:
		return out, ErrFinanceInput
	}
	if page < 1 || page > 1000000 || size < 1 || size > 100 {
		return out, ErrFinanceInput
	}
	var err error
	out.Items, out.Total, out.NeedsReviewCount, err = s.repo.SyncRecords(ctx, user, status, page, size)
	return out, err
}

func (s *FinanceSyncService) ConfirmRecord(ctx context.Context, user, id uint, in FinanceSyncCorrection) (model.FinanceSyncRecord, error) {
	name := strings.TrimSpace(in.LedgerName)
	row, err := syncRow(&ai.FinanceSyncParseResult{Kind: in.Kind, Amount: in.Amount, Currency: in.Currency, OccurredAt: in.OccurredAt, Category: in.Category, Subcategory: in.Subcategory, Account: in.Account, Note: in.Note, Tags: in.Tags})
	if err != nil || !validLedger(name) {
		return model.FinanceSyncRecord{}, ErrFinanceInput
	}
	return s.repo.ReviewSync(ctx, user, id, name, row)
}
func (s *FinanceSyncService) IgnoreRecord(ctx context.Context, user, id uint) (model.FinanceSyncRecord, error) {
	return s.repo.ReviewSync(ctx, user, id, "", nil)
}

// Limit recovery to the provider boundary. Never log a panic containing OCR data.
func (s *FinanceSyncService) parse(ctx context.Context, req ai.FinanceSyncParseRequest) (draft ai.FinanceSyncParseResult, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	defer func() {
		if recover() != nil {
			draft = ai.FinanceSyncParseResult{}
			err = ai.ErrInvalidResponse
		}
	}()
	draft, _, err = s.parser.ParseFinanceSync(ctx, req)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return
}
