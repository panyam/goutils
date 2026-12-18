package utils

import (
	"encoding/json"
	"os"
	"strings"
)

// JsonDecodeBytes decodes JSON into an any: a map[string]any, []any, string, float64, bool or nil.
// Invalid JSON returns a nil value and the json.Unmarshal error. It never exits the process,
// so bytes from an untrusted source, such as an HTML error page, are safe to pass (#16).
func JsonDecodeBytes(bytes []byte) (any, error) {
	var output any = nil
	err := json.Unmarshal(bytes, &output)
	if err != nil {
		return nil, err
	}
	return output, nil
}

// JsonReadFile reads the file at path and decodes it as a JSON object into a map[string]any.
// It returns the os.ReadFile error when the file can't be read, and the decode error when the
// contents aren't a JSON object. A top-level array or scalar is a decode error.
func JsonReadFile(path string) (any, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(string(contents)))
	var json_data map[string]any
	err = decoder.Decode(&json_data)
	if err != nil {
		return nil, err
	}
	return json_data, nil
}

// JsonWriteFile marshals data as JSON and writes it to path with perm, replacing any file there.
// It returns the json.Marshal error or the os.WriteFile error, and never exits the process.
func JsonWriteFile(data any, path string, perm os.FileMode) error {
	encdata, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(path, encdata, perm)
}

func ToJson(v any) (string, error) {
	jsonBytes, err := json.Marshal(v)
	if err != nil {
		return "invalid", err
	}
	return string(jsonBytes), nil
}
