package filter

import (
	"strconv"
	"strings"
	"time"
)

// Kind is the type of a value it holds: string, int, and so on.
type Kind string

const (
	KindInt    Kind = "int"
	KindFloat  Kind = "float"
	KindBool   Kind = "bool"
	KindList   Kind = "list"
	KindString Kind = "string"
	KindTime   Kind = "time"
	KindFunc   Kind = "func"
)

// Value is a typed literal on the right-hand side of a Condition.
type Value interface {
	// Kind reports the type of the value.
	Kind() Kind
	// String returns a readable form of the value, such as string(alice) or number(7).
	String() string
	// isValue is unexported so only types in this package can implement Value.
	isValue()
}

type (
	Str   string
	Int   int64
	Float float64
	Bool  bool
	Time  time.Time
	Func  string
	List  []Value
)

// Kind methods
func (Str) Kind() Kind   { return KindString }
func (Int) Kind() Kind   { return KindInt }
func (Float) Kind() Kind { return KindFloat }
func (Bool) Kind() Kind  { return KindBool }
func (Time) Kind() Kind  { return KindTime }
func (List) Kind() Kind  { return KindList }
func (Func) Kind() Kind  { return KindFunc }

// String methods
func (s Str) String() string   { return "string(" + string(s) + ")" }
func (s Int) String() string   { return "number(" + strconv.FormatInt(int64(s), 10) + ")" }
func (s Float) String() string { return "number(" + strconv.FormatFloat(float64(s), 'g', -1, 64) + ")" }
func (s Bool) String() string  { return "bool(" + strconv.FormatBool(bool(s)) + ")" }
func (s Time) String() string  { return "time(" + time.Time(s).Format(time.RFC3339Nano) + ")" }
func (s Func) String() string  { return "func(" + string(s) + ")" }
func (s List) String() string {
	if len(s) == 0 {
		return "list[]"
	}
	parts := make([]string, len(s))
	for i, v := range s {
		parts[i] = v.String()
	}
	return "list[ " + strings.Join(parts, ", ") + " ]"
}

// isValue methods
func (Str) isValue()   {}
func (Int) isValue()   {}
func (Float) isValue() {}
func (Bool) isValue()  {}
func (Time) isValue()  {}
func (List) isValue()  {}
func (Func) isValue()  {}
