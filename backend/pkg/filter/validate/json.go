package validate

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
)

var ErrInvalidFilter = errors.New("failed to parse and validate filter")

func ParseJSON[F ~string](raw string, s Schema[F]) (filter.Expr, error) {
	limits := s.Limits.WithDefaults()
	if len(raw) > limits.MaxBytes {
		return nil, ErrInvalidFilter
	}

	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, ErrInvalidFilter
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, ErrInvalidFilter
	}

	return walker[F]{schema: s, maxDepth: limits.MaxDepth}.node(root, 1)
}

type walker[F ~string] struct {
	schema   Schema[F]
	maxDepth int
}

func (w walker[F]) node(v any, depth int) (filter.Expr, error) {
	if depth > w.maxDepth {
		return nil, ErrInvalidFilter
	}

	obj, ok := v.(map[string]any)
	if !ok {
		return nil, ErrInvalidFilter
	}

	for _, key := range []string{"and", "or", "not"} {
		if body, ok := obj[key]; ok {
			return w.group(key, body, len(obj), depth)
		}
	}
	return w.cond(obj)
}

func (w walker[F]) group(key string, body any, members, depth int) (filter.Expr, error) {
	if members != 1 {
		return nil, ErrInvalidFilter
	}

	if key == "not" {
		child, err := w.node(body, depth+1)
		if err != nil {
			return nil, err
		}
		return filter.Not{Expr: child}, nil
	}

	items, ok := body.([]any)
	if !ok || len(items) == 0 {
		return nil, ErrInvalidFilter
	}

	children := make([]filter.Expr, 0, len(items))
	for _, item := range items {
		child, err := w.node(item, depth+1)
		if err != nil {
			return nil, err
		}
		children = append(children, child)
	}

	if key == "or" {
		return filter.Or{Exprs: children}, nil
	}
	return filter.And{Exprs: children}, nil
}

func (w walker[F]) cond(obj map[string]any) (filter.Expr, error) {
	for key := range obj {
		if key != "field" && key != "op" && key != "value" {
			return nil, ErrInvalidFilter
		}
	}

	name, ok := obj["field"].(string)
	if !ok {
		return nil, ErrInvalidFilter
	}
	opName, ok := obj["op"].(string)
	if !ok {
		return nil, ErrInvalidFilter
	}

	field, ok := w.schema.Fields[F(name)]
	if !ok {
		return nil, ErrInvalidFilter
	}
	op, ok := filter.ParseOp(opName)
	if !ok || !slices.Contains(field.Ops, op) {
		return nil, ErrInvalidFilter
	}

	cond := filter.Cond{Op: op, Field: name}
	value, hasValue := obj["value"]

	if op.IsUnary() {
		if hasValue {
			return nil, ErrInvalidFilter
		}
		return cond, nil
	}
	if !hasValue {
		return nil, ErrInvalidFilter
	}

	items, isList := value.([]any)
	if op.IsList() {
		if !isList {
			return nil, ErrInvalidFilter
		}
		list := make(filter.List, 0, len(items))
		for _, item := range items {
			v, err := scalar(field, item)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		cond.Value = list
		return cond, nil
	}

	if isList {
		return nil, ErrInvalidFilter
	}
	v, err := scalar(field, value)
	if err != nil {
		return nil, err
	}
	cond.Value = v
	return cond, nil
}

func scalar(field Field, raw any) (filter.Value, error) {
	value, ok := coerce(field.Kind, raw)
	if !ok {
		return nil, ErrInvalidFilter
	}
	for _, rule := range field.Rules {
		if err := rule(value); err != nil {
			return nil, ErrInvalidFilter
		}
	}
	return value, nil
}

func coerce(kind filter.Kind, raw any) (filter.Value, bool) {
	switch kind {
	case filter.KindInt:
		if n, ok := raw.(json.Number); ok {
			if i, err := strconv.ParseInt(n.String(), 10, 64); err == nil {
				return filter.Int(i), true
			}
		}
	case filter.KindFloat:
		if n, ok := raw.(json.Number); ok {
			if f, err := strconv.ParseFloat(n.String(), 64); err == nil {
				return filter.Float(f), true
			}
		}
	case filter.KindString:
		if s, ok := raw.(string); ok {
			return filter.Str(s), true
		}
	case filter.KindBool:
		if b, ok := raw.(bool); ok {
			return filter.Bool(b), true
		}
	case filter.KindTime:
		if s, ok := raw.(string); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				return filter.Time(t), true
			}
		}
	}
	return nil, false
}
