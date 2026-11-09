package httpx

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	et "github.com/go-playground/validator/v10/translations/en"
)

var (
	translator ut.Translator
	validate   = validator.New()
)

var (
	errInvalidBody = &errorsx.AppError{Status: http.StatusBadRequest, Message: "invalid request body"}
)

func init() {
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	locale := en.New()
	translator, _ = ut.New(locale, locale).GetTranslator("en")
	if err := et.RegisterDefaultTranslations(validate, translator); err != nil {
		panic(err)
	}
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type FieldErrors []FieldError

func (e FieldErrors) Error() string {
	parts := make([]string, len(e))
	for i, ve := range e {
		parts[i] = ve.Field + ": " + ve.Message
	}
	return strings.Join(parts, "; ")
}

// DecodeAndValidate decodes the request body as JSON into target and validates it.
// The target struct should use validator tags (validate:"...") to specify validation rules.
//
// See https://github.com/go-playground/validator for validation tag documentation.
//
// Validation failures are returned as [FieldErrors]. JSON decode failures are returned as a 400 [errorsx.AppError].
//
// Example:
//
//	type CreateUserRequest struct {
//	    Name  string `json:"name" validate:"required,min=3,max=50"`
//	    Email string `json:"email" validate:"required,email"`
//	    Age   int    `json:"age" validate:"required,gte=18,lte=120"`
//	}
//
//	var req CreateUserRequest
//	if err := httpx.DecodeAndValidate(r, &req); err != nil {
//	    var verrs httpx.FieldErrors
//	    if errorsx.As(err, &verrs) {
//	        // verrs is []{Field, Message}
//	    }
//	}
func DecodeAndValidate(r *http.Request, target any) error {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return errorsx.Wrap(errInvalidBody, "failed to decode request body")
	}

	err := validate.Struct(target)
	if err == nil {
		return nil
	}

	var verrs validator.ValidationErrors
	if errorsx.As(err, &verrs) {
		return fieldErrors(verrs)
	}
	return errorsx.Wrap(err, "validate request")
}

// QueryParam gets a query parameter and converts it to type T.
//
// Missing or empty returns the zero value. Invalid value returns the zero value and [FieldErrors].
// Unsupported T returns a plain error.
//
// Supported types: bool, string, int, int64, uint, uint64, float32, float64.
//
// Example:
//
//	limit, err := httpx.QueryParam[int](r, "limit")    // 0, nil if missing
//	name, err := httpx.QueryParam[string](r, "name")   // "", nil if missing
//	if err != nil {
//	    var verrs httpx.FieldErrors
//	    if errorsx.As(err, &verrs) {
//	        // ?limit=abc -> [{Field: "limit", Message: "limit must be a valid integer"}]
//	    }
//	}
func QueryParam[T any](r *http.Request, key string) (T, error) {
	return convert[T](key, r.URL.Query().Get(key))
}

// PathParam gets a chi path parameter and converts it to type T.
//
// Missing or empty returns the zero value. Invalid value returns the zero value and [FieldErrors].
// Unsupported T returns a plain error.
//
// Supported types: bool, string, int, int64, uint, uint64, float32, float64.
//
// Example:
//
//	id, err := httpx.PathParam[int64](r, "id")  // 0, nil if missing
//	if err != nil {
//	    var verrs httpx.FieldErrors
//	    if errorsx.As(err, &verrs) {
//	        // /users/abc -> [{Field: "id", Message: "id must be a valid integer"}]
//	    }
//	}
func PathParam[T any](r *http.Request, key string) (T, error) {
	return convert[T](key, chi.URLParam(r, key))
}

// Header gets a request header and converts it to type T.
//
// Missing or empty returns the zero value. Invalid value returns the zero value and [FieldErrors].
// Unsupported T returns a plain error.
//
// Supported types: bool, string, int, int64, uint, uint64, float32, float64.
//
// Example:
//
//	apiKey, err := httpx.Header[string](r, "X-API-Key")      // "", nil if missing
//	retryCount, err := httpx.Header[int](r, "X-Retry-Count") // 0, nil if missing
//	if err != nil {
//	    var verrs httpx.FieldErrors
//	    if errorsx.As(err, &verrs) {
//	        // X-Retry-Count: abc -> [{Field: "X-Retry-Count", Message: "X-Retry-Count must be a valid integer"}]
//	    }
//	}
func Header[T any](r *http.Request, key string) (T, error) {
	return convert[T](key, r.Header.Get(key))
}

// convert parses val as T.
func convert[T any](key, val string) (T, error) {
	var zero T
	var parse func(string) (any, error)
	var expected string

	switch any(zero).(type) {
	case string:
		return any(val).(T), nil
	case bool:
		expected = "a valid boolean"
		parse = func(s string) (any, error) { return strconv.ParseBool(s) }
	case int:
		expected = "a valid integer"
		parse = func(s string) (any, error) { return strconv.Atoi(s) }
	case int64:
		expected = "a valid integer"
		parse = func(s string) (any, error) { return strconv.ParseInt(s, 10, 64) }
	case uint:
		expected = "a valid non-negative integer"
		parse = func(s string) (any, error) {
			n, err := strconv.ParseUint(s, 10, 0)
			return uint(n), err
		}
	case uint64:
		expected = "a valid non-negative integer"
		parse = func(s string) (any, error) { return strconv.ParseUint(s, 10, 64) }
	case float32:
		expected = "a valid number"
		parse = func(s string) (any, error) {
			n, err := strconv.ParseFloat(s, 32)
			return float32(n), err
		}
	case float64:
		expected = "a valid number"
		parse = func(s string) (any, error) { return strconv.ParseFloat(s, 64) }
	default:
		return zero, errorsx.Newf("unsupported param type %s", reflect.TypeFor[T]())
	}

	if val == "" {
		return zero, nil
	}

	result, err := parse(val)
	if err != nil {
		return zero, FieldErrors{{Field: key, Message: key + " must be " + expected}}
	}
	return result.(T), nil
}

func fieldErrors(verrs validator.ValidationErrors) FieldErrors {
	out := make(FieldErrors, 0, len(verrs))
	for _, fe := range verrs {
		out = append(out, FieldError{Field: fe.Field(), Message: fe.Translate(translator)})
	}
	return out
}
