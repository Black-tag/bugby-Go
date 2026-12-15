package utils

import (
	"fmt"
	"net/url"
	"strconv"
)

const (
	DefaultListLimit = 20
	MaxListLimit     = 100
)

// ParseListParams reads optional search, limit, and skip from query values.
func ParseListParams(values url.Values) (search string, limit, skip int, err error) {
	search = values.Get("search")
	if search == "" {
		search = values.Get("q")
	}

	limit = DefaultListLimit
	if raw := values.Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return "", 0, 0, &RequestValidationError{Message: "limit has an invalid type"}
		}
		if limit > MaxListLimit {
			return "", 0, 0, &RequestValidationError{Message: fmt.Sprintf("limit cannot exceed %d", MaxListLimit)}
		}
	}

	skip = 0
	if raw := values.Get("skip"); raw != "" {
		skip, err = strconv.Atoi(raw)
		if err != nil || skip < 0 {
			return "", 0, 0, &RequestValidationError{Message: "skip has an invalid type"}
		}
	}

	return search, limit, skip, nil
}