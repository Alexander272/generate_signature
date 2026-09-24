package services

import (
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// evalCondition возвращает true, если условие выполнено для строки значения.
func evalCondition(c models.Condition, row map[string]interface{}) bool {
	v, exists := row[c.Var]
	val := ""
	if exists && v != nil {
		val = valueToString(v)
	}

	switch c.Op {
	case "not_empty":
		return exists && strings.TrimSpace(val) != ""
	case "empty":
		return !exists || strings.TrimSpace(val) == ""
	case "true":
		return strings.EqualFold(strings.TrimSpace(val), "true") || (exists && isTruthy(v))
	case "false":
		return !exists || strings.EqualFold(strings.TrimSpace(val), "false") || (!isTruthy(v))
	case "equals":
		return exists && strings.TrimSpace(val) == strings.TrimSpace(c.Value)
	case "not_equals":
		return !exists || strings.TrimSpace(val) != strings.TrimSpace(c.Value)
	default:
		return true
	}
}

// allConditions выполнены, только если условие не пусто и все правила истинны.
func allConditions(conds []models.Condition, row map[string]interface{}) bool {
	if len(conds) == 0 {
		return true
	}
	for _, c := range conds {
		if !evalCondition(c, row) {
			return false
		}
	}
	return true
}

// filterConditionsByRow удаляет скрытые условиями блоки и атомы.
// Применяется ПОСЛЕ подстановки переменных, чтобы значения были уже заполнены.
func filterByConditions(structure *models.Structure, row map[string]interface{}) {
	if structure == nil {
		return
	}
	kept := structure.Blocks[:0]
	for _, b := range structure.Blocks {
		if !allConditions(b.Conditions, row) {
			continue
		}
		for ci := range b.Cells {
			atoms := b.Cells[ci].Atoms[:0]
			for _, a := range b.Cells[ci].Atoms {
				if allConditions(a.Conditions, row) {
					atoms = append(atoms, a)
				}
			}
			b.Cells[ci].Atoms = atoms
		}
		kept = append(kept, b)
	}
	structure.Blocks = kept
}

func isTruthy(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(strings.TrimSpace(t), "true") || t == "1"
	default:
		return false
	}
}

func valueToString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(t)
	}
}
