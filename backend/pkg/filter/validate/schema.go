package validate

import "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"

const (
	DefaultMaxDepth = 10
	DefaultMaxBytes = 4096
)

// Schema is the source of truth for the filter configuration.
type Schema[F ~string] struct {
	Fields map[F]Field
	Limits Limits
}

// Field describes one filterable field: its type, the operators it accepts and the
// rules each value must pass.
type Field struct {
	IsList bool
	Kind   filter.Kind
	Ops    []filter.Op
	Rules  []filter.Rule
}

// Limits represents the constraint on the filter.
type Limits struct {
	MaxBytes int
	MaxDepth int
}

// WithDefaults returns the limits with every zero field replaced by its default.
func (l Limits) WithDefaults() Limits {
	if l.MaxBytes == 0 {
		l.MaxBytes = DefaultMaxBytes
	}
	if l.MaxDepth == 0 {
		l.MaxDepth = DefaultMaxDepth
	}
	return l
}
