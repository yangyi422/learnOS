package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	"learnos/internal/repository"
	"learnos/internal/service"
	"net/http"
	"strconv"
)

func syncBody(c *gin.Context, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		syncData(c, nil, service.ErrFinanceInput)
		return false
	}
	return true
}

func (h *Handler) financeSync(c *gin.Context) {
	u, ok := projectUserID(c)
	var in service.FinanceSyncInput
	if !ok || !syncBody(c, &in) {
		return
	}
	result, err := h.financeSyncService.Sync(c.Request.Context(), u, in)
	if err != nil || result.Deduplicated {
		syncData(c, result, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": result})
}
func (h *Handler) financeSyncConfig(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	var in *service.FinanceSyncConfigInput
	if c.Request.Method == http.MethodPut {
		if !syncBody(c, &in) {
			return
		}
		if in == nil {
			syncData(c, nil, service.ErrFinanceInput)
			return
		}
		out, err := h.financeSyncService.UpdateConfig(c.Request.Context(), u, *in)
		syncData(c, out, err)
		return
	}
	out, err := h.financeSyncService.GetConfig(c.Request.Context(), u)
	syncData(c, out, err)
}
func (h *Handler) financeSyncRecords(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	out, err := h.financeSyncService.ListRecords(c.Request.Context(), u, c.DefaultQuery("status", "all"), page, size)
	syncData(c, out, err)
}

func syncIDs(c *gin.Context) (uint, uint, bool) {
	u, ok := projectUserID(c)
	if !ok {
		return 0, 0, false
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil || id == 0 {
		syncData(c, nil, service.ErrFinanceInput)
		return 0, 0, false
	}
	return u, uint(id), true
}
func (h *Handler) financeSyncConfirm(c *gin.Context) {
	u, id, ok := syncIDs(c)
	var in service.FinanceSyncCorrection
	if !ok || !syncBody(c, &in) {
		return
	}
	out, err := h.financeSyncService.ConfirmRecord(c.Request.Context(), u, id, in)
	syncData(c, out, err)
}
func (h *Handler) financeSyncIgnore(c *gin.Context) {
	u, id, ok := syncIDs(c)
	if !ok {
		return
	}
	out, err := h.financeSyncService.IgnoreRecord(c.Request.Context(), u, id)
	syncData(c, out, err)
}

func syncData(c *gin.Context, data any, err error) {
	switch {
	case errors.Is(err, service.ErrFinanceInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "FINANCE_SYNC_INVALID", "message": "请检查同步参数、金额、时间和分类。", "retryable": false}})
	case errors.Is(err, repository.ErrFinanceConflict):
		c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "FINANCE_SYNC_CONFLICT", "message": "账单状态已变化，请刷新后核对。", "retryable": false}})
	default:
		financeData(c, data, err)
	}
}
