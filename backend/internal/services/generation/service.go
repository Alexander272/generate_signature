// Package generation — генерация подписей по шаблону для одной строки
// значений или пачки строк (CSV/UI-таблица), запись в файловое хранилище
// и реестр сгенерированных подписей.
package generation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	"github.com/google/uuid"
)

// TemplateProvider — источник шаблонов (реализуется сервисом шаблонов).
type TemplateProvider interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error)
}

// SignatureDataProvider — источник сохранённых значений (реализуется
// сервисом signaturedata).
type SignatureDataProvider interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.SignatureData, error)
}

// Registry — реестр сгенерированных подписей (реализуется
// postgres.GeneratedSignature).
type Registry interface {
	Upsert(ctx context.Context, gen *models.GeneratedSignature) error
	GetByKey(ctx context.Context, key string) (*models.GeneratedSignature, error)
	List(ctx context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error)
	DeleteByKey(ctx context.Context, key string) error
}

type Service struct {
	templates TemplateProvider
	data      SignatureDataProvider
	builder   *builder.BuilderService
	storage   *storage.Service
	registry  Registry
}

func New(templates TemplateProvider, data SignatureDataProvider, bld *builder.BuilderService, store *storage.Service, registry Registry) *Service {
	return &Service{templates: templates, data: data, builder: bld, storage: store, registry: registry}
}

// Row — одна строка значений для генерации.
type Row struct {
	Values          map[string]any
	SignatureDataID *uuid.UUID
}

type Failure struct {
	Index           int        `json:"index"`
	Key             string     `json:"key,omitempty"`
	SignatureDataID *uuid.UUID `json:"signatureDataId,omitempty"`
	Error           string     `json:"error"`
}

type BatchResult struct {
	TemplateID uuid.UUID `json:"templateId"`
	Generated  []string  `json:"generated"`
	Failed     []Failure `json:"failed"`
}

// GenerateOne рендерит подпись по одному набору значений, пишет её в
// хранилище по ключу и фиксирует запись в реестре.
func (s *Service) GenerateOne(ctx context.Context, templateID uuid.UUID, key string, values map[string]any, dataID *uuid.UUID) (string, error) {
	html, err := s.render(ctx, templateID, values)
	if err != nil {
		return "", err
	}
	if err := s.storage.Save(key, html); err != nil {
		return "", err
	}
	if s.registry != nil {
		gen := &models.GeneratedSignature{TemplateID: templateID, SignatureDataID: dataID, Key: key}
		if err := s.registry.Upsert(ctx, gen); err != nil {
			return "", fmt.Errorf("реестр сгенерированных подписей: %w", err)
		}
	}
	return key, nil
}

// GenerateBatch генерирует подписи по всем строкам. Ключ файла — slug от
// email сотрудника: по нему подписи потом забирает Thunderbird-плагин.
// Для сегментной почты ({local}@домен) email синтезируется из local и
// домена шаблона (см. deriveKey/emailDomainFromBlocks). Дубли ключей
// внутри пачки получают суффиксы -2, -3…; ошибки по отдельным строкам не
// прерывают пачку, а собираются в Failed.
func (s *Service) GenerateBatch(ctx context.Context, templateID uuid.UUID, rows []Row, keyField string) (*BatchResult, error) {
	result := &BatchResult{
		TemplateID: templateID,
		Generated:  []string{},
		Failed:     []Failure{},
	}

	// Домен для синтеза email из local берём из блоков шаблона один раз на
	// пачку; недоступный шаблон — не фатально: строки и так упадут на
	// рендере по отдельности, а без домена deriveKey деградирует к local.
	emailDomain := ""
	if tpl, err := s.templates.GetByID(ctx, templateID); err == nil && tpl != nil {
		emailDomain = emailDomainFromBlocks(tpl.Blocks)
	}

	seen := map[string]bool{}
	for i, row := range rows {
		key := deriveKey(row.Values, keyField, emailDomain)
		if key == "" {
			result.Failed = append(result.Failed, Failure{
				Index:           i,
				SignatureDataID: row.SignatureDataID,
				Error:           "не удалось определить ключ: пустые значения полей-кандидатов",
			})
			continue
		}
		base := key
		for n := 2; seen[key]; n++ {
			key = fmt.Sprintf("%s-%d", base, n)
		}
		seen[key] = true

		if _, err := s.GenerateOne(ctx, templateID, key, row.Values, row.SignatureDataID); err != nil {
			result.Failed = append(result.Failed, Failure{
				Index:           i,
				Key:             key,
				SignatureDataID: row.SignatureDataID,
				Error:           err.Error(),
			})
			continue
		}
		result.Generated = append(result.Generated, key)
	}
	return result, nil
}

// RegenerateTemplate заново рендерит все подписи шаблона из реестра по
// сохранённым значениям (после правки шаблона). Строки без привязанных
// значений (генерировались ad-hoc) попадают в Failed.
func (s *Service) RegenerateTemplate(ctx context.Context, templateID uuid.UUID) (*BatchResult, error) {
	if s.registry == nil {
		return nil, fmt.Errorf("реестр сгенерированных подписей не подключён")
	}
	entries, err := s.registry.List(ctx, &templateID)
	if err != nil {
		return nil, err
	}

	// Ключ для регенерации фиксирован реестром, а не выводится заново.
	result := &BatchResult{TemplateID: templateID, Generated: []string{}, Failed: []Failure{}}
	for i, e := range entries {
		if e.SignatureDataID == nil {
			result.Failed = append(result.Failed, Failure{
				Index: i,
				Key:   e.Key,
				Error: "нет сохранённых значений: подпись генерировалась ad-hoc",
			})
			continue
		}
		data, err := s.data.GetByID(ctx, *e.SignatureDataID)
		if err != nil {
			result.Failed = append(result.Failed, Failure{
				Index:           i,
				Key:             e.Key,
				SignatureDataID: e.SignatureDataID,
				Error:           "сохранённые значения не найдены",
			})
			continue
		}
		if _, err := s.GenerateOne(ctx, templateID, e.Key, data.Values, e.SignatureDataID); err != nil {
			result.Failed = append(result.Failed, Failure{
				Index:           i,
				Key:             e.Key,
				SignatureDataID: e.SignatureDataID,
				Error:           err.Error(),
			})
			continue
		}
		result.Generated = append(result.Generated, e.Key)
	}
	return result, nil
}

// ListGenerated возвращает записи реестра (по шаблону, если задан).
func (s *Service) ListGenerated(ctx context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error) {
	if s.registry == nil {
		return nil, fmt.Errorf("реестр сгенерированных подписей не подключён")
	}
	return s.registry.List(ctx, templateID)
}

// GetSignatureByEmail ищет сгенерированную подпись по email сотрудника.
// Ключ выводится тем же Slugify, что и в deriveKey, поэтому email
// "ivanov@sealur.ru" находит ключ "ivanov-sealur-ru". Version — хеш
// HTML: стабилен для одной подписи и меняется при перегенерировании.
func (s *Service) GetSignatureByEmail(ctx context.Context, email string) (*models.SignatureByEmail, error) {
	key := Slugify(email)
	html, err := s.storage.Get(key)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(html))
	return &models.SignatureByEmail{
		Key:     key,
		HTML:    html,
		Version: hex.EncodeToString(sum[:]),
	}, nil
}

// DeleteGenerated удаляет файл и запись реестра. Отсутствующий файл не
// мешает убрать запись из реестра; отсутствующая запись при живом файле
// не ошибка.
func (s *Service) DeleteGenerated(ctx context.Context, key string) error {
	fileErr := s.storage.Delete(key)
	if fileErr != nil && !errors.Is(fileErr, os.ErrNotExist) {
		return fileErr
	}
	if s.registry != nil {
		regErr := s.registry.DeleteByKey(ctx, key)
		if regErr != nil && fileErr == nil {
			return regErr
		}
	}
	return fileErr
}

func (s *Service) render(ctx context.Context, templateID uuid.UUID, values map[string]any) (string, error) {
	tpl, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return "", err
	}
	// Общие значения шаблона (companyName и т.п.) подмешиваются под значения
	// строки здесь, в единственной точке рендера генерации: GenerateOne,
	// GenerateBatch и RegenerateTemplate получают их все, а сохранённые
	// SignatureData остаются разреженными (без дублей общих данных).
	html, err := s.builder.Preview(models.DefaultTheme(), tpl.Blocks, builder.MergeValues(tpl.DefaultValues, values))
	if err != nil {
		return "", err
	}
	return html, nil
}

// deriveKey выводит ключ файла (slug). Приоритет — email сотрудника:
// по нему Thunderbird-плагин потом находит подпись. Если в строке только
// local (сегментная почта карточки), email синтезируется как local@domain,
// где domain — из шаблона (emailDomainFromBlocks). keyField="local" при
// этом напрямую НЕ используется: slug от голого local не совпадёт с
// поиском по полному email.
func deriveKey(values map[string]any, keyField string, emailDomain string) string {
	candidates := []string{}
	if keyField != "" && keyField != "local" {
		candidates = append(candidates, anyToString(values[keyField]))
	}
	if v := strings.TrimSpace(anyToString(values["email"])); v != "" {
		candidates = append(candidates, v)
	}
	local := strings.TrimSpace(anyToString(values["local"]))
	if local != "" && emailDomain != "" {
		candidates = append(candidates, local+"@"+emailDomain)
	}
	for _, k := range []string{"name", "fullName", "companyName"} {
		v := anyToString(values[k])
		if v != "" {
			candidates = append(candidates, v)
		}
	}
	// Голый local — последний фолбэк, когда домен из шаблона не извлёкся.
	if local != "" {
		candidates = append(candidates, local)
	}
	for _, c := range candidates {
		if slug := Slugify(c); slug != "" {
			return slug
		}
	}
	return ""
}

// emailDomainFromBlocks ищет в конфигах блоков шаблон сегментной почты
// "{{local}}@домен" (у identityCard — собранное значение base.email, у
// разгруппированного дерева — value/href вида "mailto:{{local}}@домен")
// и возвращает домен. Нет такого шаблона — пустая строка.
func emailDomainFromBlocks(blocks []models.TemplateBlock) string {
	var fromValue func(v any) string
	fromValue = func(v any) string {
		switch t := v.(type) {
		case string:
			return domainFromLocalTemplate(t)
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if d := fromValue(t[k]); d != "" {
					return d
				}
			}
		case []any:
			for _, item := range t {
				if d := fromValue(item); d != "" {
					return d
				}
			}
		}
		return ""
	}
	var fromBlock func(b models.TemplateBlock) string
	fromBlock = func(b models.TemplateBlock) string {
		if d := fromValue(b.Config); d != "" {
			return d
		}
		for _, col := range b.Columns {
			for _, child := range col {
				if d := fromBlock(child); d != "" {
					return d
				}
			}
		}
		return ""
	}
	for _, b := range blocks {
		if d := fromBlock(b); d != "" {
			return d
		}
	}
	return ""
}

// domainFromLocalTemplate распознаёт "{{local}}@домен" (с необязательным
// префиксом mailto:): левая часть после удаления пробелов — ровно
// плейсхолдер local, правая — литеральный домен без плейсхолдеров.
func domainFromLocalTemplate(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "mailto:"))
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 {
		return ""
	}
	if strings.ReplaceAll(s[:at], " ", "") != "{{local}}" {
		return ""
	}
	domain := strings.ToLower(strings.TrimSpace(s[at+1:]))
	if domain == "" || strings.Contains(domain, "{{") || !strings.Contains(domain, ".") {
		return ""
	}
	for _, r := range domain {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '.' && r != '-' {
			return ""
		}
	}
	return domain
}

func anyToString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

// DisplayName — человекочитаемое название для импортированной строки данных.
func DisplayName(values map[string]any, index int) string {
	for _, k := range []string{"name", "fullName", "email", "companyName"} {
		if s := strings.TrimSpace(anyToString(values[k])); s != "" {
			return s
		}
	}
	return fmt.Sprintf("Строка %d", index+1)
}

var ruTranslit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// Slugify приводит произвольную строку (email, ФИО) к безопасному ключу
// файла: латиница+цифры, разделители `-`/`_`, транслитерация кириллицы.
// Пустой или полностью неалфавитный ввод даёт пустую строку.
func Slugify(s string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if repl, ok := ruTranslit[r]; ok {
			if repl != "" {
				b.WriteString(repl)
				lastDash = false
			}
			continue
		}
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_':
			if !lastDash {
				b.WriteRune(r)
				lastDash = true
			}
		default:
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-_")
	if len(out) > 80 {
		out = strings.TrimRight(out[:80], "-_")
	}
	return out
}
