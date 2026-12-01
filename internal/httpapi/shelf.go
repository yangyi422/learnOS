package httpapi

import (
	"bytes"
	"errors"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func (h *Handler) SetShelf(shelf *service.ShelfService) { h.shelf = shelf }

func shelfError(c *gin.Context, err error) {
	var bodyLimit *http.MaxBytesError
	status, code, message := 500, "SHELF_ERROR", "书库操作失败，请重试。"
	switch {
	case errors.Is(err, service.ErrShelfInput):
		status, code, message = 400, "SHELF_INPUT", "请检查填写的书籍信息或筛选条件。"
	case errors.Is(err, service.ErrShelfFormat):
		status, code, message = 400, "SHELF_FORMAT", "请选择有效的 EPUB 或 PDF 文件。"
	case errors.Is(err, service.ErrShelfTooLarge), errors.As(err, &bodyLimit):
		status, code, message = 413, "SHELF_FILE_LIMIT", "单个文件最多 32 MiB。"
	case errors.Is(err, repository.ErrShelfDuplicate):
		status, code, message = 409, "SHELF_DUPLICATE", "这份文件已在书库或回收站中。"
	case errors.Is(err, repository.ErrShelfQuota):
		status, code, message = 409, "SHELF_QUOTA", "书库已达 1 GiB 容量上限，请清理回收站后重试。"
	case errors.Is(err, repository.ErrShelfConflict):
		status, code, message = 409, "SHELF_CONFLICT", "书籍已更新，请刷新书库后重试。"
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, code, message = 404, "SHELF_NOT_FOUND", "这本书或文件不可用。"
	}
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "retryable": status >= 500}})
}

func shelfBookID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("book"), 10, 32)
	if err != nil || id == 0 {
		shelfError(c, service.ErrShelfInput)
		return 0, false
	}
	return uint(id), true
}

func (h *Handler) shelfList(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	c.Header("Cache-Control", "private, no-store")
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	view := c.DefaultQuery("view", "shelf")
	if err != nil || view != "shelf" && view != "trash" {
		shelfError(c, service.ErrShelfInput)
		return
	}
	rows, total, err := h.shelf.List(c.Request.Context(), user, view == "trash", c.Query("q"), c.Query("status"), page)
	if err != nil {
		shelfError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"items": rows, "total": total, "page_size": service.ShelfPageSize}})
}

func (h *Handler) shelfUpload(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok || !imageSameOrigin(c) {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.ShelfMaxBytes+(64<<10))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		shelfError(c, service.ErrShelfInput)
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		shelfError(c, service.ErrShelfInput)
		return
	}
	row, err := h.shelf.Upload(c.Request.Context(), user, part.FileName(), part)
	if err != nil {
		shelfError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": row})
}

func (h *Handler) shelfEdit(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok || !imageSameOrigin(c) {
		return
	}
	id, ok := shelfBookID(c)
	if !ok {
		return
	}
	var input service.ShelfEdit
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
	if err := c.ShouldBindJSON(&input); err != nil {
		shelfError(c, service.ErrShelfInput)
		return
	}
	if err := h.shelf.Edit(c.Request.Context(), user, id, input); err != nil {
		shelfError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"updated": true}})
}

func (h *Handler) shelfRemove(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok || !imageSameOrigin(c) {
		return
	}
	id, ok := shelfBookID(c)
	if !ok {
		return
	}
	action := c.Param("action")
	var input struct {
		Version uint `json:"version"`
		Confirm bool `json:"confirm"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	if c.ShouldBindJSON(&input) != nil || action == "purge" && !input.Confirm {
		shelfError(c, service.ErrShelfInput)
		return
	}
	if err := h.shelf.Remove(c.Request.Context(), user, id, input.Version, action); err != nil {
		shelfError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"updated": true}})
}

func (h *Handler) shelfFile(c *gin.Context) {
	h.sendShelfFile(c, false)
}

func (h *Handler) sendShelfFile(c *gin.Context, opds bool) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := shelfBookID(c)
	if !ok {
		return
	}
	row, err := h.shelf.File(c.Request.Context(), user, id)
	if err != nil {
		shelfError(c, err)
		return
	}
	contentType := "application/octet-stream"
	if opds {
		contentType = shelfBookMIME(row.Format)
	}
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": row.OriginalName}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Header("Cross-Origin-Resource-Policy", "same-origin")
	http.ServeContent(c.Writer, c.Request, "", row.CreatedAt, bytes.NewReader(row.Content))
}

func (h *Handler) shelfCover(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	id, ok := shelfBookID(c)
	if !ok {
		return
	}
	row, err := h.shelf.Cover(c.Request.Context(), user, id)
	if err != nil {
		shelfError(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-cache")
	c.Header("Cross-Origin-Resource-Policy", "same-origin")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Header("Content-Type", row.CoverMIME)
	http.ServeContent(c.Writer, c.Request, "", row.CreatedAt, bytes.NewReader(row.Cover))
}
