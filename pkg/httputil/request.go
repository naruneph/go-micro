package httputil

import (
	"encoding/json"
	stderrors "errors"
	"io"
	"net/http"

	"github.com/naruneph/go-micro/pkg/errors"
)

// MaxBodySize is the maximum allowed request body size (1MB)
const MaxBodySize = 1 << 20

// DecodeJSON reads and decodes JSON from request body
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.BadRequest("request body is empty")
	}

	r.Body = http.MaxBytesReader(nil, r.Body, MaxBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return handleDecodeError(err)
	}

	// Check for trailing data
	if err := decoder.Decode(&struct{}{}); !stderrors.Is(err, io.EOF) {
		return errors.BadRequest("request body must contain only a single JSON object")
	}

	return nil
}

func handleDecodeError(err error) error {
	var maxBytesErr *http.MaxBytesError
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	switch {
	case stderrors.As(err, &maxBytesErr):
		return errors.BadRequest("request body too large")
	case stderrors.Is(err, io.EOF):
		return errors.BadRequest("request body is empty")
	case stderrors.Is(err, io.ErrUnexpectedEOF):
		return errors.BadRequest("request body is incomplete")
	case stderrors.As(err, &syntaxErr):
		return errors.BadRequest("invalid JSON syntax")
	case stderrors.As(err, &typeErr):
		return errors.BadRequest("invalid type for field: " + typeErr.Field)
	default:
		return errors.BadRequest("invalid JSON: " + err.Error())
	}
}

// DecodeJSONStrict decodes JSON and validates using validator
func DecodeJSONStrict(r *http.Request, dst any, validate func(any) error) error {
	if err := DecodeJSON(r, dst); err != nil {
		return err
	}

	if validate != nil {
		if err := validate(dst); err != nil {
			return errors.InvalidInput(err.Error())
		}
	}

	return nil
}

// GetBearerToken extracts the bearer token from the Authorization header
func GetBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(auth) > len(prefix) && auth[:len(prefix)] == prefix {
		return auth[len(prefix):]
	}
	return ""
}
