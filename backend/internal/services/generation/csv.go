package generation

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
)

// ColumnMapping — соответствие колонки CSV ключу поля шаблона.
type ColumnMapping struct {
	Column string `json:"column"`
	Key    string `json:"key"`
}

// ParseCSV разбирает CSV с заголовками в строки значений по ключам полей.
//
// Если mapping задан, используются только пары из него (ключи проверяются
// по fields — списку доступных полей шаблона). Если не задан, колонки
// сопоставляются автоматически: заголовок равен ключу поля или его подписи
// (без учёта регистра); несопоставленные колонки игнорируются.
// Пустые строки пропускаются, короткие строки дополняются пустыми значениями.
func ParseCSV(r io.Reader, fields []builder.FieldSpec, mapping []ColumnMapping) ([]Row, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("разбор CSV: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("пустой CSV")
	}

	headers := make([]string, len(records[0]))
	for i, h := range records[0] {
		h = strings.TrimPrefix(h, "\ufeff")
		headers[i] = strings.TrimSpace(h)
	}

	colKeys, err := resolveColumns(headers, fields, mapping)
	if err != nil {
		return nil, err
	}

	rows := []Row{}
	for _, rec := range records[1:] {
		if isEmptyRecord(rec) {
			continue
		}
		values := map[string]any{}
		for idx, key := range colKeys {
			if key == "" {
				continue
			}
			val := ""
			if idx < len(rec) {
				val = strings.TrimSpace(rec[idx])
			}
			values[key] = val
		}
		rows = append(rows, Row{Values: values})
	}
	return rows, nil
}

func resolveColumns(headers []string, fields []builder.FieldSpec, mapping []ColumnMapping) ([]string, error) {
	colKeys := make([]string, len(headers))

	if len(mapping) > 0 {
		byColumn := map[string]string{}
		for _, m := range mapping {
			if !fieldExists(fields, m.Key) {
				return nil, fmt.Errorf("неизвестный ключ поля %q в маппинге", m.Key)
			}
			byColumn[m.Column] = m.Key
		}
		for col := range byColumn {
			if !containsString(headers, col) {
				return nil, fmt.Errorf("колонка %q из маппинга не найдена в CSV", col)
			}
		}
		for i, h := range headers {
			colKeys[i] = byColumn[h] // "" для колонок вне маппинга — игнорируются
		}
		return colKeys, nil
	}

	for i, h := range headers {
		for _, f := range fields {
			if f.Key == h || strings.EqualFold(f.Label, h) {
				colKeys[i] = f.Key
				break
			}
		}
	}
	return colKeys, nil
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func fieldExists(fields []builder.FieldSpec, key string) bool {
	for _, f := range fields {
		if f.Key == key {
			return true
		}
	}
	return false
}

func isEmptyRecord(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
