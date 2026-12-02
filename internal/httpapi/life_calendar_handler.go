package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"learnos/internal/model"
	"learnos/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SetLifeCalendar(cal *service.LifeCalendarService) {
	h.lifeCalendar = cal
}

func lifeCalendarError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrCalendarInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "CALENDAR_INPUT_INVALID", "message": "请检查填写的日期或范围是否正确。", "retryable": false}})
	case errors.Is(err, service.ErrCalendarNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "CALENDAR_NOT_FOUND", "message": "记录已不存在，请刷新后重试。", "retryable": false}})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "CALENDAR_ERROR", "message": "日历数据操作失败，请稍后重试。", "retryable": true}})
	}
}

func (h *Handler) GetLifeCalendarMonth(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	c.Header("Cache-Control", "private, no-store")
	view, err := h.lifeCalendar.MonthView(c.Request.Context(), userID, c.Query("month"), c.Query("today"))
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": view})
}

func (h *Handler) GetLifeCalendarReminders(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	c.Header("Cache-Control", "private, no-store")
	items, err := h.lifeCalendar.Reminders(c.Request.Context(), userID, c.Query("today"))
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) UpdateLifeCalendarSetting(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	var input service.PeriodSettingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.UpdateSetting(c.Request.Context(), userID, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": saved})
}

func (h *Handler) RecordPeriodCycle(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	var input service.PeriodInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.RecordPeriod(c.Request.Context(), userID, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": saved})
}

func (h *Handler) UpdatePeriodCycle(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	var input service.PeriodInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.UpdatePeriod(c.Request.Context(), userID, id, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": saved})
}

func (h *Handler) DeletePeriodCycle(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	if err := h.lifeCalendar.DeletePeriod(c.Request.Context(), userID, id); err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"deleted": true}})
}

func (h *Handler) RecordIntimacyLog(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	var input service.IntimacyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.RecordIntimacy(c.Request.Context(), userID, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": saved})
}

func (h *Handler) DeleteIntimacyLog(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	if err := h.lifeCalendar.DeleteIntimacy(c.Request.Context(), userID, c.Param("date")); err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"deleted": true}})
}

func (h *Handler) CreateSpecialDate(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	var input service.SpecialDateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.CreateSpecialDate(c.Request.Context(), userID, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": saved})
}

func (h *Handler) UpdateSpecialDate(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	var input service.SpecialDateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		lifeCalendarError(c, service.ErrCalendarInput)
		return
	}
	saved, err := h.lifeCalendar.UpdateSpecialDate(c.Request.Context(), userID, id, input)
	if err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": saved})
}

func (h *Handler) DeleteSpecialDate(c *gin.Context) {
	userID, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	if err := h.lifeCalendar.DeleteSpecialDate(c.Request.Context(), userID, id); err != nil {
		lifeCalendarError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"deleted": true}})
}

func (h *Handler) ServeLifeCalendarICal(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	if h.lifeCalendar == nil || h.apiTokens == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	rawToken := strings.TrimSpace(c.Param("token"))
	principal, err := h.AuthenticateAPIToken(c.Request.Context(), rawToken)
	if err != nil || !principal.Allows(model.TokenScopeCalendarICal) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	feed, err := h.lifeCalendar.BuildICalFeed(c.Request.Context(), principal.UserID, time.Now())
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(feed))
}
