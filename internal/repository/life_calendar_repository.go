package repository

import (
	"context"
	"errors"

	"learnos/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var ErrCalendarNotFound = errors.New("calendar record not found")

type LifeCalendarRepository struct {
	db *gorm.DB
}

func NewLifeCalendarRepository(db *gorm.DB) *LifeCalendarRepository {
	// Silent logger prevents private notes and health/intimacy fields from appearing in SQL logs.
	return &LifeCalendarRepository{
		db: db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}),
	}
}

func (r *LifeCalendarRepository) GetOrInitSetting(ctx context.Context, userID uint) (model.PeriodSetting, error) {
	var setting model.PeriodSetting
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&setting).Error
	if err == nil {
		return setting, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PeriodSetting{}, err
	}
	setting = model.PeriodSetting{
		UserID:              userID,
		DefaultCycleDays:    28,
		DefaultDurationDays: 5,
		RemindAdvanceDays:   3,
		ShowBuiltInHolidays: true,
	}
	if createErr := r.db.WithContext(ctx).Create(&setting).Error; createErr != nil {
		if retryErr := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&setting).Error; retryErr == nil {
			return setting, nil
		}
		return model.PeriodSetting{}, createErr
	}
	return setting, nil
}

func (r *LifeCalendarRepository) SaveSetting(ctx context.Context, setting *model.PeriodSetting) error {
	return r.db.WithContext(ctx).Save(setting).Error
}

func (r *LifeCalendarRepository) ListPeriods(ctx context.Context, userID uint) ([]model.PeriodCycle, error) {
	var rows []model.PeriodCycle
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("start_date ASC, id ASC").Find(&rows).Error
	return rows, err
}

func (r *LifeCalendarRepository) GetPeriod(ctx context.Context, userID, id uint) (model.PeriodCycle, error) {
	var row model.PeriodCycle
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PeriodCycle{}, ErrCalendarNotFound
	}
	return row, err
}

func (r *LifeCalendarRepository) GetPeriodByStart(ctx context.Context, userID uint, startDate string) (model.PeriodCycle, error) {
	var row model.PeriodCycle
	err := r.db.WithContext(ctx).Where("user_id = ? AND start_date = ?", userID, startDate).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PeriodCycle{}, ErrCalendarNotFound
	}
	return row, err
}

func (r *LifeCalendarRepository) CreatePeriod(ctx context.Context, row *model.PeriodCycle) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *LifeCalendarRepository) SavePeriod(ctx context.Context, row *model.PeriodCycle) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *LifeCalendarRepository) DeletePeriod(ctx context.Context, userID, id uint) error {
	res := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.PeriodCycle{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCalendarNotFound
	}
	return nil
}

func (r *LifeCalendarRepository) ListIntimacyRange(ctx context.Context, userID uint, fromDate, toDate string) ([]model.IntimacyLog, error) {
	var rows []model.IntimacyLog
	q := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if fromDate != "" {
		q = q.Where("occurred_on >= ?", fromDate)
	}
	if toDate != "" {
		q = q.Where("occurred_on <= ?", toDate)
	}
	err := q.Order("occurred_on ASC").Find(&rows).Error
	return rows, err
}

func (r *LifeCalendarRepository) LatestIntimacyBeforeOrOn(ctx context.Context, userID uint, onOrBefore string) (*model.IntimacyLog, error) {
	var row model.IntimacyLog
	err := r.db.WithContext(ctx).Where("user_id = ? AND occurred_on <= ?", userID, onOrBefore).Order("occurred_on DESC").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *LifeCalendarRepository) GetIntimacyByDate(ctx context.Context, userID uint, date string) (*model.IntimacyLog, error) {
	var row model.IntimacyLog
	err := r.db.WithContext(ctx).Where("user_id = ? AND occurred_on = ?", userID, date).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *LifeCalendarRepository) SaveIntimacy(ctx context.Context, row *model.IntimacyLog) error {
	if row.ID == 0 {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *LifeCalendarRepository) DeleteIntimacyByDate(ctx context.Context, userID uint, date string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND occurred_on = ?", userID, date).Delete(&model.IntimacyLog{}).Error
}

func (r *LifeCalendarRepository) ListSpecialDates(ctx context.Context, userID uint) ([]model.SpecialDate, error) {
	var rows []model.SpecialDate
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("month ASC, day ASC, id ASC").Find(&rows).Error
	return rows, err
}

func (r *LifeCalendarRepository) GetSpecialDate(ctx context.Context, userID, id uint) (model.SpecialDate, error) {
	var row model.SpecialDate
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.SpecialDate{}, ErrCalendarNotFound
	}
	return row, err
}

func (r *LifeCalendarRepository) CreateSpecialDate(ctx context.Context, row *model.SpecialDate) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *LifeCalendarRepository) SaveSpecialDate(ctx context.Context, row *model.SpecialDate) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *LifeCalendarRepository) DeleteSpecialDate(ctx context.Context, userID, id uint) error {
	res := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.SpecialDate{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCalendarNotFound
	}
	return nil
}
