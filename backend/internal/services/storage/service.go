// Package storage — файловое хранилище сгенерированных подписей:
// HTML рендерится builder-ом и пишется в папку на сервере по ключу
// (например, email сотрудника или id генерации), оттуда отдаётся по запросу.
package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrInvalidKey — ключ не проходит валидацию (пустой, недопустимые символы,
// выход за пределы папки). Выделяется, чтобы вызывающий мог отличить
// клиентскую ошибку (400) от сбоя файловой системы (500).
var ErrInvalidKey = errors.New("некорректный ключ подписи")

// Service пишет и читает HTML-подписи в одной папке.
// Ключ — безопасное имя файла без расширения: только [A-Za-z0-9._-],
// без разделителей пути и ".." (защита от path traversal через ключ).
type Service struct {
	dir     string
	maxSize int64 // <=0 — без лимита
}

// New создаёт папку хранилища при необходимости.
func New(dir string, maxSize int64) (*Service, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("storage: пустая папка")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("storage: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("storage: create dir %s: %w", abs, err)
	}
	return &Service{dir: abs, maxSize: maxSize}, nil
}

// Dir возвращает папку хранилища.
func (s *Service) Dir() string { return s.dir }

// Save атомарно записывает подпись по ключу: сначала временный файл в той
// же папке, затем rename — читатель никогда не увидит полузаписанный файл.
func (s *Service) Save(key, html string) error {
	path, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if strings.TrimSpace(html) == "" {
		return fmt.Errorf("storage: пустой HTML для ключа %q", key)
	}
	if s.maxSize > 0 && int64(len(html)) > s.maxSize {
		return fmt.Errorf("storage: подпись %q превышает лимит %d байт", key, s.maxSize)
	}

	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("storage: create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // после успешного rename файла уже нет — no-op

	if _, err := tmp.WriteString(html); err != nil {
		tmp.Close()
		return fmt.Errorf("storage: write %q: %w", key, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("storage: sync %q: %w", key, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("storage: close %q: %w", key, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("storage: rename %q: %w", key, err)
	}
	return nil
}

// Get читает ранее сохранённую подпись. Отсутствие файла — ошибка,
// удовлетворяющая errors.Is(err, os.ErrNotExist).
func (s *Service) Get(key string) (string, error) {
	path, err := s.pathFor(key)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("storage: read %q: %w", key, err)
	}
	return string(raw), nil
}

// List возвращает ключи всех сохранённых подписей (имена файлов без ".html"),
// отсортированные по возрастанию. Временные файлы записи не попадают.
func (s *Service) List() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("storage: list: %w", err)
	}
	keys := []string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".html") {
			keys = append(keys, strings.TrimSuffix(name, ".html"))
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func (s *Service) Delete(key string) error {
	path, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("storage: delete %q: %w", key, err)
	}
	return nil
}

func (s *Service) pathFor(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", fmt.Errorf("%w: пустой ключ", ErrInvalidKey)
	}
	for _, r := range key {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '.' || r == '_' || r == '-'
		if !ok {
			return "", fmt.Errorf("%w: недопустимый символ в ключе %q", ErrInvalidKey, key)
		}
	}
	if strings.Contains(key, "..") {
		return "", fmt.Errorf("%w: недопустимый ключ %q", ErrInvalidKey, key)
	}

	path := filepath.Join(s.dir, key+".html")
	// Страховка поверх проверки символов: путь обязан остаться в папке.
	rel, err := filepath.Rel(s.dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: ключ %q выходит за пределы папки", ErrInvalidKey, key)
	}
	return path, nil
}
