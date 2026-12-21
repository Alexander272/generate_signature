package storage

import (
	"errors"
	"os"
	"testing"
)

func TestSaveGetDeleteRoundtrip(t *testing.T) {
	svc, err := New(t.TempDir(), 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := svc.Save("ivanov-sealur", "<b>подпись</b>"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := svc.Save("petrova-sealur", "вторая"); err != nil {
		t.Fatalf("Save second: %v", err)
	}
	keys, err := svc.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(keys) != 2 || keys[0] != "ivanov-sealur" || keys[1] != "petrova-sealur" {
		t.Errorf("List = %v, want [ivanov-sealur petrova-sealur]", keys)
	}
	got, err := svc.Get("ivanov-sealur")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "<b>подпись</b>" {
		t.Errorf("got %q", got)
	}

	// Перезапись по тому же ключу.
	if err := svc.Save("ivanov-sealur", "новая"); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	got, _ = svc.Get("ivanov-sealur")
	if got != "новая" {
		t.Errorf("after overwrite got %q", got)
	}

	if err := svc.Delete("ivanov-sealur"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get("ivanov-sealur"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected ErrNotExist after delete, got %v", err)
	}
}

func TestKeyValidationAndLimits(t *testing.T) {
	svc, err := New(t.TempDir(), 10)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	for _, bad := range []string{"", " ", "../evil", "a/b", "a\\b", "..", "a..b", "ключ"} {
		if err := svc.Save(bad, "x"); err == nil {
			t.Errorf("key %q: expected error, got nil", bad)
		}
	}
	if err := svc.Save("ok", "12345678901"); err == nil {
		t.Error("expected max size error (11 > 10)")
	}
	if err := svc.Save("ok", "   "); err == nil {
		t.Error("expected error for empty html")
	}
	// После всех отказов валидная запись работает, а временных файлов не осталось.
	if err := svc.Save("ok", "12345"); err != nil {
		t.Fatalf("valid save after failures: %v", err)
	}
	entries, err := os.ReadDir(svc.Dir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "ok.html" {
			t.Errorf("unexpected file left in storage: %s", e.Name())
		}
	}
}
