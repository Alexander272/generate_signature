package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseDotEnv(t *testing.T) {
	content := "# комментарий\n" +
		"\n" +
		"PLAIN=hello\n" +
		"export EXPORTED=world\n" +
		"QUOTED=\"a=b c\"\n" +
		"SINGLE='single quoted'\n" +
		"WITH_EQ=pass=word=1\n" +
		"SPACED =  value  \n" +
		"COMMENTED=value # хвост\n" +
		"NO_EQUALS_LINE\n" +
		"=orphan\n"

	vars := parseDotEnv(content)
	want := map[string]string{
		"PLAIN":     "hello",
		"EXPORTED":  "world",
		"QUOTED":    "a=b c",
		"SINGLE":    "single quoted",
		"WITH_EQ":   "pass=word=1",
		"SPACED":    "value",
		"COMMENTED": "value",
	}
	if len(vars) != len(want) {
		t.Fatalf("vars = %+v, want %d keys", vars, len(want))
	}
	for k, v := range want {
		if vars[k] != v {
			t.Errorf("%s = %q, want %q", k, vars[k], v)
		}
	}
}

func TestLoadDotEnvDoesNotOverrideExisting(t *testing.T) {
	t.Setenv("DOTENV_TEST_EXISTING", "from-env")
	t.Setenv("DOTENV_TEST_NEW", "") // ensure clean slate semantics below
	_ = os.Unsetenv("DOTENV_TEST_NEW")

	path := filepath.Join(t.TempDir(), ".env")
	content := "DOTENV_TEST_EXISTING=from-file\nDOTENV_TEST_NEW=fresh\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv("DOTENV_TEST_EXISTING"); got != "from-env" {
		t.Errorf("existing env overridden: %q", got)
	}
	if got := os.Getenv("DOTENV_TEST_NEW"); got != "fresh" {
		t.Errorf("new var not loaded: %q", got)
	}

	if err := LoadDotEnv(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Errorf("missing file should not be an error: %v", err)
	}
}
