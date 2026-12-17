package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Хелперы сериализации JSON-полей для pgx (сканирование jsonb-колонок).

// JSONScan — декодирует значение из БД (jsonb) в структуру dst.
func JSONScan(src any, dst any) error {
	if src == nil {
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unexpected type %T for json scan", src)
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, dst)
}

// JSONValue — кодирует структуру в JSON-строку для записи в jsonb-колонку.
func JSONValue(v any) (driver.Value, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

// StringList — JSON-массив строк (например variables_used пресета).
type StringList []string

// Scan implements sql.Scanner.
func (s *StringList) Scan(src any) error {
	if src == nil {
		*s = StringList{}
		return nil
	}
	return JSONScan(src, s)
}

// Value implements driver.Valuer.
func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		s = StringList{}
	}
	return JSONValue(s)
}
