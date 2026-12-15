package repository

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"learnos/internal/model"
)

const adviceKey = "user_id = ? AND ledger_id = ? AND month = ? AND currency = ?"

func adviceConflict(fields ...string) clause.OnConflict {
	return clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "ledger_id"}, {Name: "month"}, {Name: "currency"}},
		DoUpdates: clause.AssignmentColumns(append(fields, "updated_at")),
	}
}

func (r *FinanceRepository) GetBudgetsForMonth(ctx context.Context, user, ledger uint, month, currency string) ([]model.FinanceBudget, error) {
	var rows []model.FinanceBudget
	err := r.db.WithContext(ctx).Where("user_id = ? AND ledger_id = ? AND month IN ? AND currency = ?", user, ledger, []string{"", month}, currency).Find(&rows).Error
	return rows, err
}

func (r *FinanceRepository) UpsertBudget(ctx context.Context, b *model.FinanceBudget) error {
	return r.db.WithContext(ctx).Clauses(adviceConflict("target_minor")).Create(b).Error
}

func (r *FinanceRepository) DeleteBudget(ctx context.Context, user, ledger uint, month, currency string) error {
	return r.db.WithContext(ctx).Where(adviceKey, user, ledger, month, currency).Delete(&model.FinanceBudget{}).Error
}

func (r *FinanceRepository) GetMonthlyAdvice(ctx context.Context, user, ledger uint, month, currency string) (model.FinanceMonthlyAdvice, error) {
	var a model.FinanceMonthlyAdvice
	err := r.db.WithContext(ctx).Where(adviceKey, user, ledger, month, currency).First(&a).Error
	return a, err
}

func (r *FinanceRepository) UpsertMonthlyAdvice(ctx context.Context, a *model.FinanceMonthlyAdvice) error {
	return r.db.WithContext(ctx).Clauses(adviceConflict("generated_date", "target_minor", "snapshot_expense_minor", "snapshot_tx_count", "advice_json", "provider", "model", "prompt_version", "generated_at")).Create(a).Error
}

// Finance transaction times are stored as local YYYY-MM-DD HH:MM:SS.
func (r *FinanceRepository) PrimaryCurrency(ctx context.Context, ledger uint, month string) (string, error) {
	var row struct {
		Currency   string
		MonthCount int
	}
	err := r.db.WithContext(ctx).Model(&model.FinanceTransaction{}).
		Where("ledger_id = ? AND currency <> ''", ledger).
		Select("currency, SUM(CASE WHEN substr(occurred_at,1,7) = ? THEN 1 ELSE 0 END) AS month_count", month).
		Group("currency").Order("month_count DESC, COUNT(*) DESC, currency").Limit(1).
		Scan(&row).Error
	currency := row.Currency
	if currency == "" {
		currency = "CNY"
	}
	return currency, err
}

func (r *FinanceRepository) expenses(ctx context.Context, ledger uint, currency, from, until string) *gorm.DB {
	return r.db.WithContext(ctx).Model(&model.FinanceTransaction{}).
		Where("ledger_id = ? AND currency = ? AND kind = 'expense' AND occurred_at >= ? AND occurred_at < ?", ledger, currency, from, until)
}

func (r *FinanceRepository) ExpenseSnapshot(ctx context.Context, ledger uint, currency, month string) (int64, int, error) {
	var row struct {
		Total int64
		N     int
	}
	err := r.expenses(ctx, ledger, currency, month, month+"-32").Select("COALESCE(SUM(amount_minor),0) AS total, COUNT(*) AS n").Scan(&row).Error
	return row.Total, row.N, err
}

type FinanceExpenseGroup struct {
	Month, Category, Subcategory string
	Total                        int64
	N                            int
}

func (r *FinanceRepository) ExpenseGroups(ctx context.Context, ledger uint, currency, from, until string) ([]FinanceExpenseGroup, error) {
	var rows []FinanceExpenseGroup
	err := r.expenses(ctx, ledger, currency, from, until).
		Select("substr(occurred_at,1,7) AS month, category, subcategory, SUM(amount_minor) AS total, COUNT(*) AS n").
		Group("month, category, subcategory").Order("month, total DESC, category, subcategory").Scan(&rows).Error
	return rows, err
}

func (r *FinanceRepository) LargestExpenses(ctx context.Context, ledger uint, currency, month string) ([]model.FinanceTransaction, error) {
	var rows []model.FinanceTransaction
	err := r.expenses(ctx, ledger, currency, month, month+"-32").Where("amount_minor > 0").
		Select("occurred_at, category, subcategory, amount_minor, note").Order("amount_minor DESC, id DESC").Limit(5).Find(&rows).Error
	return rows, err
}
