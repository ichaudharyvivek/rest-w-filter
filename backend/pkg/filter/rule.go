package filter

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var errUnexpectedValue = errors.New("has an unexpected value type")

// Rule checks one value and returns an error when it is not acceptable.
type Rule func(v Value) error

// IntMin rejects an int below min.
func IntMin(min int64) Rule {
	return func(v Value) error {
		n, ok := v.(Int)
		if !ok {
			return errUnexpectedValue
		}
		if int64(n) < min {
			return fmt.Errorf("must be at least %d", min)
		}
		return nil
	}
}

// IntMax rejects an int above max.
func IntMax(max int64) Rule {
	return func(v Value) error {
		n, ok := v.(Int)
		if !ok {
			return errUnexpectedValue
		}
		if int64(n) > max {
			return fmt.Errorf("must be at most %d", max)
		}
		return nil
	}
}

// FloatMin rejects a float below min.
func FloatMin(min float64) Rule {
	return func(v Value) error {
		n, ok := v.(Float)
		if !ok {
			return errUnexpectedValue
		}
		if float64(n) < min {
			return fmt.Errorf("must be at least %g", min)
		}
		return nil
	}
}

// FloatMax rejects a float above max.
func FloatMax(max float64) Rule {
	return func(v Value) error {
		n, ok := v.(Float)
		if !ok {
			return errUnexpectedValue
		}
		if float64(n) > max {
			return fmt.Errorf("must be at most %g", max)
		}
		return nil
	}
}

// OneOf rejects a string that is not one of values.
func OneOf(values ...string) Rule {
	allowed := slices.Clone(values)
	return func(v Value) error {
		s, ok := v.(Str)
		if !ok {
			return errUnexpectedValue
		}
		if !slices.Contains(allowed, string(s)) {
			return fmt.Errorf("must be one of: %s", strings.Join(allowed, ", "))
		}
		return nil
	}
}

// MinLen rejects a string shorter than n characters.
func MinLen(n int) Rule {
	return func(v Value) error {
		s, ok := v.(Str)
		if !ok {
			return errUnexpectedValue
		}
		if utf8.RuneCountInString(string(s)) < n {
			return fmt.Errorf("must be at least %d characters", n)
		}
		return nil
	}
}

// MaxLen rejects a string longer than n characters.
func MaxLen(n int) Rule {
	return func(v Value) error {
		s, ok := v.(Str)
		if !ok {
			return errUnexpectedValue
		}
		if utf8.RuneCountInString(string(s)) > n {
			return fmt.Errorf("must be at most %d characters", n)
		}
		return nil
	}
}

// Pattern rejects a string that does not match re.
func Pattern(re *regexp.Regexp) Rule {
	return func(v Value) error {
		s, ok := v.(Str)
		if !ok {
			return errUnexpectedValue
		}
		if !re.MatchString(string(s)) {
			return fmt.Errorf("has an invalid format")
		}
		return nil
	}
}
