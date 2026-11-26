package httpapi

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"learnos/internal/repository"
	"learnos/internal/service"
	"net/http"
	"strconv"
	"time"
)

func valueItemData(c *gin.Context, data interface{}, err error) {
	if err == nil {
		c.JSON(200, gin.H{"data": data})
		return
	}
	status, msg := 500, "物品暂时无法读取或保存，请重试。"
	if errors.Is(err, service.ErrValueItemInput) {
		status, msg = 400, "请检查物品信息、购买日期及预计使用年限（1–100 整数年）；生命周期操作须符合当前状态，操作日期不能早于已有记录。"
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		status, msg = 404, "物品不存在。"
	} else if errors.Is(err, repository.ErrValueItemConflict) {
		status, msg = 409, "物品已变化，请刷新后重试。"
	}
	c.JSON(status, gin.H{"error": gin.H{"code": "VALUE_ITEM_REQUEST_FAILED", "message": msg, "retryable": status >= 500}})
}

func (h *Handler) TransitionValueItem(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	d, ok := valueItemToday(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32768)
	var in service.ValueLifecycleInput
	if c.ShouldBindJSON(&in) != nil {
		valueItemData(c, nil, service.ErrValueItemInput)
		return
	}
	a, e := h.valueItems.Transition(c.Request.Context(), u, id, in, d)
	valueItemData(c, a, e)
}
func valueItemToday(c *gin.Context) (time.Time, bool) {
	d, e := service.ValueItemDate(c.Query("date"))
	if e != nil {
		valueItemData(c, nil, e)
		return d, false
	}
	return d, true
}
func (h *Handler) ListValueItems(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	d, ok := valueItemToday(c)
	if !ok {
		return
	}
	f := service.ValueItemFilter{Search: c.Query("search"), Category: c.Query("category"), Sort: c.Query("sort"), Order: c.Query("order"), Page: 1, PageSize: 30}
	for key, dest := range map[string]*int{"page": &f.Page, "page_size": &f.PageSize} {
		if raw := c.Query(key); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil {
				valueItemData(c, nil, service.ErrValueItemInput)
				return
			}
			*dest = n
		}
	}
	a, e := h.valueItems.List(c.Request.Context(), u, f, d)
	valueItemData(c, a, e)
}
func (h *Handler) ValueItemStatistics(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	d, ok := valueItemToday(c)
	if !ok {
		return
	}
	a, e := h.valueItems.Statistics(c.Request.Context(), u, d)
	valueItemData(c, a, e)
}
func (h *Handler) GetValueItem(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	d, ok := valueItemToday(c)
	if !ok {
		return
	}
	a, e := h.valueItems.Get(c.Request.Context(), u, id, d)
	valueItemData(c, a, e)
}
func (h *Handler) SaveValueItem(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	var id uint
	if c.Param("id") != "" {
		id, ok = projectPathID(c, "id")
		if !ok {
			return
		}
	}
	d, ok := valueItemToday(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32768)
	var in service.ValueItemInput
	if c.ShouldBindJSON(&in) != nil {
		valueItemData(c, nil, service.ErrValueItemInput)
		return
	}
	a, e := h.valueItems.Save(c.Request.Context(), u, id, in, d)
	valueItemData(c, a, e)
}
func (h *Handler) DeleteValueItem(c *gin.Context) {
	u, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := projectPathID(c, "id")
	if !ok {
		return
	}
	v, e := strconv.ParseUint(c.Query("version"), 10, 32)
	if e != nil {
		valueItemData(c, nil, service.ErrValueItemInput)
		return
	}
	e = h.valueItems.Delete(c.Request.Context(), u, id, uint(v))
	valueItemData(c, gin.H{"deleted": e == nil}, e)
}
