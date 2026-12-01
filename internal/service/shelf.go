package service

import (
	"context"
	"errors"
	"io"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"learnos/internal/librarymedia"
	"learnos/internal/model"
	"learnos/internal/repository"
)

const ShelfMaxBytes = 32 << 20
const shelfQuota = 1 << 30
const ShelfPageSize = 24

var ErrShelfInput = errors.New("invalid shelf input")
var ErrShelfFormat = errors.New("invalid EPUB or PDF")
var ErrShelfTooLarge = errors.New("shelf file too large")

type ShelfService struct {
	repo    *repository.ShelfRepository
	uploads chan struct{}
}

func NewShelfService(repo *repository.ShelfRepository) *ShelfService {
	return &ShelfService{repo: repo, uploads: make(chan struct{}, 2)}
}

type ShelfEdit struct {
	Title         string `json:"title"`
	Authors       string `json:"authors"`
	ReadingStatus string `json:"reading_status"`
	Version       uint   `json:"version"`
}

func validShelfStatus(status string) bool {
	switch status {
	case "unread", "reading", "finished", "paused", "abandoned":
		return true
	}
	return false
}

func cleanShelfText(value string, limit int) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, strings.ToValidUTF8(value, ""))
	value = strings.TrimSpace(value)
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func (s *ShelfService) Upload(ctx context.Context, user uint, name string, body io.Reader) (model.ShelfBook, error) {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	ext := path.Ext(name)
	format := strings.TrimPrefix(strings.ToLower(ext), ".")
	if format != "epub" && format != "pdf" {
		return model.ShelfBook{}, ErrShelfFormat
	}
	select {
	case s.uploads <- struct{}{}:
		defer func() { <-s.uploads }()
	case <-ctx.Done():
		return model.ShelfBook{}, ctx.Err()
	}
	content, err := io.ReadAll(io.LimitReader(body, ShelfMaxBytes+1))
	if err != nil {
		return model.ShelfBook{}, err
	}
	if len(content) > ShelfMaxBytes {
		return model.ShelfBook{}, ErrShelfTooLarge
	}

	meta, err := readShelfMetadata(content, format)
	if err != nil {
		return model.ShelfBook{}, err
	}
	stem := cleanShelfText(strings.TrimSuffix(name, ext), 180)
	stem = strings.TrimSpace(strings.NewReplacer("\n", " ", "\t", " ").Replace(stem))
	if stem == "" {
		stem = "未命名"
	}
	title := cleanShelfText(meta.title, 200)
	if title == "" {
		title = stem
	}
	now := time.Now().UTC()
	row := model.ShelfBook{
		UserID: user, SHA256: librarymedia.Hash(content), Title: title,
		Authors: cleanShelfText(meta.authors, 400), Publisher: cleanShelfText(meta.publisher, 200),
		Description: cleanShelfText(meta.description, 3000), ReadingStatus: "unread",
		Format: format, OriginalName: stem + "." + format, Size: int64(len(content)), Content: content,
		CoverMIME: meta.coverMIME, Cover: meta.cover, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	err = s.repo.Create(ctx, &row, shelfQuota)
	row.Content, row.Cover = nil, nil
	return row, err
}

func (s *ShelfService) List(ctx context.Context, user uint, trash bool, search, status string, page int) ([]model.ShelfBook, int64, error) {
	return s.list(ctx, user, repository.ShelfListQuery{Trash: trash, Search: search, Status: status, Page: page})
}

func (s *ShelfService) Catalog(ctx context.Context, user uint, search, format, order string, page int) ([]model.ShelfBook, int64, error) {
	if format != "" && format != "epub" && format != "pdf" {
		return nil, 0, ErrShelfInput
	}
	return s.list(ctx, user, repository.ShelfListQuery{Search: search, Format: format, Order: order, Page: page})
}

func (s *ShelfService) list(ctx context.Context, user uint, opts repository.ShelfListQuery) ([]model.ShelfBook, int64, error) {
	opts.Search = strings.TrimSpace(opts.Search)
	if opts.Page < 1 || opts.Page > 100000 || utf8.RuneCountInString(opts.Search) > 200 || opts.Status != "" && !validShelfStatus(opts.Status) {
		return nil, 0, ErrShelfInput
	}
	opts.PageSize = ShelfPageSize
	return s.repo.List(ctx, user, opts)
}

func (s *ShelfService) File(ctx context.Context, user, id uint) (model.ShelfBook, error) {
	return s.repo.File(ctx, user, id)
}

func (s *ShelfService) Cover(ctx context.Context, user, id uint) (model.ShelfBook, error) {
	return s.repo.Cover(ctx, user, id)
}

func (s *ShelfService) Edit(ctx context.Context, user, id uint, input ShelfEdit) error {
	title, authors := strings.TrimSpace(input.Title), strings.TrimSpace(input.Authors)
	if title == "" || title != cleanShelfText(title, 200) || authors != cleanShelfText(authors, 400) ||
		!validShelfStatus(input.ReadingStatus) || input.Version == 0 {
		return ErrShelfInput
	}
	return s.repo.Update(ctx, user, id, input.Version, false, map[string]any{
		"title": title, "authors": authors, "reading_status": input.ReadingStatus,
	})
}

func (s *ShelfService) Remove(ctx context.Context, user, id, version uint, action string) error {
	if version == 0 {
		return ErrShelfInput
	}
	switch action {
	case "trash":
		return s.repo.Update(ctx, user, id, version, false, map[string]any{"deleted_at": time.Now().UTC()})
	case "restore":
		return s.repo.Update(ctx, user, id, version, true, map[string]any{"deleted_at": nil})
	case "purge":
		return s.repo.Purge(ctx, user, id, version)
	default:
		return ErrShelfInput
	}
}
