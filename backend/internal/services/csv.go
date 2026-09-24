package services

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// ParseCSVRows читает CSV с заголовками в первой строке, применяет маппинг
// колонок на переменные и возвращает список строк-мап (ключ = VarKey).
// Колонки, имя которых совпадает с переменной, подхватываются автоматически.
func ParseCSVRows(reader io.Reader, mapping []models.CSVMapping) ([]map[string]interface{}, error) {
	csvReader := csv.NewReader(reader)
	csvReader.Comma = ';'
	csvReader.LazyQuotes = true

	raw, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read csv. error: %w", err)
	}
	if len(raw) == 0 {
		return nil, nil
	}

	headers := raw[0]
	pos := map[string]int{}
	for i, h := range headers {
		pos[strings.TrimSpace(h)] = i
	}

	recs := make([]map[string]interface{}, 0)
	for _, line := range raw[1:] {
		if len(line) == 0 || strings.TrimSpace(line[0]) == "" {
			continue
		}
		rec := map[string]interface{}{}
		for _, m := range mapping {
			colIdx, ok := pos[m.CSVColumn]
			if !ok || colIdx >= len(line) {
				continue
			}
			rec[m.VarKey] = strings.TrimSpace(line[colIdx])
		}
		// Автоподбор без маппинга: колонка с тем же именем = переменная.
		for h, idx := range pos {
			if _, exists := rec[h]; !exists && idx < len(line) {
				rec[h] = strings.TrimSpace(line[idx])
			}
		}
		recs = append(recs, rec)
	}
	return recs, nil
}