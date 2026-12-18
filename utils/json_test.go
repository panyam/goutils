package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestJsonDecodeBytes(t *testing.T) {
	v, err := JsonDecodeBytes([]byte(`{"a": [1, "b"]}`))
	if err != nil {
		t.Fatalf("JsonDecodeBytes: %v", err)
	}
	want := map[string]any{"a": []any{1.0, "b"}}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("JsonDecodeBytes = %#v, want %#v", v, want)
	}
}

func TestJsonDecodeBytesInvalid(t *testing.T) {
	v, err := JsonDecodeBytes([]byte("<html>"))
	if err == nil {
		t.Fatalf("JsonDecodeBytes(<html>) returned no error, value %#v", v)
	}
	if v != nil {
		t.Errorf("JsonDecodeBytes(<html>) value = %#v, want nil", v)
	}
}

func TestJsonWriteFileThenRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := JsonWriteFile(map[string]any{"k": "v"}, path, 0o644); err != nil {
		t.Fatalf("JsonWriteFile: %v", err)
	}
	v, err := JsonReadFile(path)
	if err != nil {
		t.Fatalf("JsonReadFile: %v", err)
	}
	want := map[string]any{"k": "v"}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("JsonReadFile = %#v, want %#v", v, want)
	}
}

func TestJsonReadFileInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("<html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := JsonReadFile(path); err == nil {
		t.Fatal("JsonReadFile on invalid JSON returned no error")
	}
}

func TestJsonReadFileMissing(t *testing.T) {
	if _, err := JsonReadFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("JsonReadFile on a missing file returned no error")
	}
}

func TestJsonWriteFileUnwritable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-dir", "data.json")
	if err := JsonWriteFile(map[string]any{"k": "v"}, path, 0o644); err == nil {
		t.Fatal("JsonWriteFile into a missing directory returned no error")
	}
}
