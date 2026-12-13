package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// RequestValidationError is returned when incoming payload does not match the request model.
type RequestValidationError struct {
	Message string
}

func (e *RequestValidationError) Error() string {
	return e.Message
}

// ValidateRequest checks payload keys and JSON types against fields on model (pass a zero value struct).
// Example: ValidateRequest(body, CreateUserRequest{})
func ValidateRequest(payload map[string]any, model any) error {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}
	if modelType.Kind() != reflect.Struct {
		return errors.New("model must be a struct")
	}

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		name := jsonFieldName(field)
		if name == "" {
			continue
		}

		value, exists := payload[name]
		required := field.Tag.Get("required") == "true"

		if required && (!exists || value == nil || isEmptyValue(value)) {
			return &RequestValidationError{Message: fmt.Sprintf("%s is required", name)}
		}
		if !exists {
			continue
		}

		if err := validateFieldType(name, value, field.Type); err != nil {
			return err
		}
	}

	return nil
}

// BindRequest maps a validated payload into a request struct.
func BindRequest(payload map[string]any, dest any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func jsonFieldName(field reflect.StructField) string {
	tag := field.Tag.Get("json")
	if tag == "" || tag == "-" {
		return ""
	}
	return strings.SplitN(tag, ",", 2)[0]
}

func isEmptyValue(value any) bool {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	default:
		return false
	}
}

func validateFieldType(name string, value any, fieldType reflect.Type) error {
	switch fieldType.Kind() {
	case reflect.String:
		if _, ok := value.(string); !ok {
			return invalidType(name)
		}
	case reflect.Bool:
		if _, ok := value.(bool); !ok {
			return invalidType(name)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		if !isJSONNumber(value) {
			return invalidType(name)
		}
	}
	return nil
}

func isJSONNumber(value any) bool {
	switch value.(type) {
	case float64, int, int64, json.Number:
		return true
	default:
		return false
	}
}

func invalidType(name string) error {
	return &RequestValidationError{Message: fmt.Sprintf("%s has an invalid type", name)}
}

// IsRequestValidationError reports whether err is a failed ValidateRequest check.
func IsRequestValidationError(err error) (*RequestValidationError, bool) {
	var validationErr *RequestValidationError
	if errors.As(err, &validationErr) {
		return validationErr, true
	}
	return nil, false
}