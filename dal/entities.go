package dal

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/panyam/goutils/utils"
)

type JsonField map[string]interface{}

func (j *JsonField) Map() map[string]interface{} {
	return *j
}

// Scan implements sql.Scanner. It decodes a JSON object held in a string column into j.
// A nil value or the string "null" leaves j untouched. A non-string value, invalid JSON, or JSON
// that isn't an object returns an error and leaves j untouched.
func (j *JsonField) Scan(value interface{}) error {
	if value != nil && value != "null" {
		bytes, ok := value.(string)
		if !ok {
			return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", value))
		}

		res, err := utils.JsonDecodeBytes([]byte(bytes))
		if err != nil {
			return err
		}
		obj, ok := res.(map[string]interface{})
		if !ok {
			return fmt.Errorf("JsonField: expected a JSON object, got %T", res)
		}
		*j = JsonField(obj)
	}
	return nil
}

// Value return json value, implement driver.Valuer interface
func (j JsonField) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	js, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(js), nil
}
