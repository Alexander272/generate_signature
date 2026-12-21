package config

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// LoadDotEnv читает .env-файл и подставляет значения в окружение процесса,
// НЕ перезаписывая уже заданные переменные: реальные env (контейнер, шелл)
// имеют приоритет над файлом. Отсутствующий файл — не ошибка: в проде
// секреты приходят снаружи, а не из образа.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open dotenv %s: %w", path, err)
	}
	defer f.Close()

	raw, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("read dotenv %s: %w", path, err)
	}

	for key, val := range parseDotEnv(string(raw)) {
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("setenv %s: %w", key, err)
			}
		}
	}
	return nil
}

// parseDotEnv разбирает содержимое .env: строки KEY=VALUE, комментарии #,
// префикс export, одинарные/двойные кавычки вокруг значения. Значение
// может содержать '=' (режется по первому).
func parseDotEnv(content string) map[string]string {
	vars := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key == "" {
			continue
		}

		switch {
		case len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"':
			if unq, err := strconv.Unquote(val); err == nil {
				val = unq
			}
		case len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'':
			val = val[1 : len(val)-1]
		default:
			// Незакавыченное значение: отрезаем хвостовой комментарий.
			if i := strings.Index(val, " #"); i >= 0 {
				val = strings.TrimSpace(val[:i])
			}
		}
		vars[key] = val
	}
	return vars
}
