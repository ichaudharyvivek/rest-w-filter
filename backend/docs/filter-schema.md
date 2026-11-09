# Filter Schema: How It Works and How It Is Used

Status: implemented in `backend/pkg/filter/validate` and `backend/internal/domain/asset_filter.go`, except `ParseDSL`. Companion to `filter.md`, which has the overall design. This document goes deep on one piece, the schema, and walks one request through it. Code samples for other resources (section 9) are illustrative.

## 1. What a schema is

A schema is the contract between one resource and the filter machinery. It answers four questions for the validator, and nothing else:

1. Which fields can be filtered? (anything not listed is rejected)
2. What type is each field?
3. Which operators does each field accept?
4. Which values are acceptable for each field? (ranges, enums, lengths)

It is configuration only: a plain value that is the single source of truth for what is filterable on a resource. It has no constructor, no hidden state and no behaviour of its own, and it contains no SQL, no column names and no HTTP. The functions in `pkg/filter` take the schema as an argument and read it each time they parse or validate. The resource only writes it.

```
internal/domain (per resource)             pkg/filter/validate (shared)
┌──────────────────────────────┐          ┌──────────────────────────────────────┐
│ AssetField constants         │          │ Schema, Field, Limits types          │
│ AssetFilter = Schema{...}    │ ───────▶ │ ParseJSON(raw, schema)               │
│   configuration only         │ passed   │ ParseDSL(raw, schema)   (later)      │
└──────────────────────────────┘ as arg   │   behaviour, reads the config        │
                                          └──────────────────────────────────────┘
```

Adding a resource means writing a new `Schema`. `pkg/filter` is never edited.

Where the files live (full tree in `filter.md` section 3): the types and functions above are in `backend/pkg/filter/validate/`, each resource's schema is in `backend/internal/domain/<resource>_filter.go`, and the handler helper is `backend/internal/transport/http/helpers/filter.go`.

## 2. Anatomy

```go
type Schema[F ~string] struct {
    Fields map[F]Field
    Limits Limits
}

type Field struct {
    IsList bool
    Kind   filter.Kind
    Ops    []filter.Op
    Rules  []filter.Rule
}

type Limits struct {
    MaxBytes int
    MaxDepth int
}
```

| Piece           | Meaning                                                                                                                                   |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `Fields`        | The allowlist. Key is the typed field name (section 3). Not in the map means the client gets an `unknown field` error                              |
| `Field.Kind`    | The scalar type of one value of this field: `KindInt`, `KindFloat`, `KindString`, `KindBool`. Drives coercion (JSON `7` becomes `Int(7)`) |
| `Field.IsList`  | The column itself holds a list (`tags`, `openPorts`). `Kind` is then the type of one element                                              |
| `Field.Ops`     | Required and non-empty. Exactly the operators this field accepts. No defaults, no shared sets                                             |
| `Field.Rules`   | Constraints on each value. For `in`/`nin`, each list item is checked. Not applied to unary operators, which carry no value                |
| `Schema.Limits` | Optional. Size and depth caps for the whole filter. A field left at zero uses the package default (section 5)                             |

### Rules

A `filter.Rule` is defined in `pkg/filter/rule.go` as `func(v filter.Value) error`. It is a plain function that receives one coerced value and returns an error, or nil when the value is acceptable. The built-in rules are small constructors:

| Rule                     | Fits   | Rejects             |
| ------------------------ | ------ | ------------------- |
| `IntMin(n)`, `IntMax(n)` | Int    | below `n`, above `n` |
| `FloatMin(n)`, `FloatMax(n)` | Float | below `n`, above `n` |
| `OneOf(values...)`       | String | not in the list     |
| `MinLen(n)`, `MaxLen(n)` | String | too short, too long |
| `Pattern(re)`            | String | no regexp match     |

Min and Max are separate rules, so a bound can be one-sided and a range is simply both, for example `filter.IntMin(1), filter.IntMax(5)`. They are split by kind so an int bound and a float bound cannot be mixed up, and so `int64` values are not compared through `float64`. Both ends are inclusive.

A rule that only one resource needs is just a function in that resource's package:

```go
func knownAssetType(known func(string) bool) filter.Rule {
    return func(v filter.Value) error {
        s, ok := v.(filter.Str)
        if !ok || !known(string(s)) {
            return errors.New("is not a known asset type")
        }
        return nil
    }
}
```

Nothing checks that a rule fits the field's kind when the schema is declared. A rule on the wrong kind (for example `MaxLen` on an int field) fails when a filter uses that field. A test that filters on every field in the schema catches it (section 11).

## 3. Typed field names

Each resource already has a named string type and constants (`domain.AssetField`, `domain.AssetID`, and so on). The schema should use them as its keys so a typo is a compile error, and so the same constants key the repository's column map.

The `~string` constraint on `Schema[F]` lets any such type be used:

```go
validate.Schema[domain.AssetField]{
    Fields: map[domain.AssetField]validate.Field{
        domain.AssetCriticality: {...},
    },
}
```

The AST itself stays untyped: `filter.Cond.Field` is a `string`, because the AST is shared by every resource. Typed names exist where a resource declares things (schema, column map). They are converted at the edge, `domain.AssetField(cond.Field)`, in one place, the repository. Because the value has already passed validation, that conversion cannot produce an unknown field.

Trade-off: a generic `Schema[F]` ties declaration to a named type, which a plain `map[string]Field` would not. The gain is that `AssetFilter` and the asset column map can both be keyed by `AssetField`, and a startup test can compare the two key sets. If you prefer plain strings, the rest of this document is unchanged.

## 4. The asset schema

In `internal/domain`, next to the field constants. Fields that cannot be filtered yet are left out on purpose:

| Left out                               | Why                                                                                        |
| -------------------------------------- | ------------------------------------------------------------------------------------------ |
| `metadata`, `vulnerabilities`          | `jsonb`; not supported in v1 (`filter.md` section 1)                                       |
| `lastSeenAt`, `createdAt`, `updatedAt` | `filter` has no time kind yet (`filter.md` Q5). They are added to this schema when it does |

The schema is implemented in `backend/internal/domain/asset_filter.go`. Its bounds come from the table definition in `migrations/00001_create_assets.sql`, so the filter never accepts a value the column could not hold:

| Field | Kind | Rule | Source |
| ----- | ---- | ---- | ------ |
| `id` | string | UUID pattern | `uuid` column |
| `name` | string | `MaxLen(255)` | `varchar(255)` |
| `owner` | string | `MaxLen(255)` | `varchar(255)` |
| `assetType` | string | `MaxLen(50)` | `varchar(50)`; the set of valid values is not defined anywhere in the repo, so there is no `OneOf` |
| `criticality` | int | `IntMin(1)` and `IntMax(5)` | `CHECK (criticality BETWEEN 1 AND 5)` |
| `riskScore` | float | `FloatMin(0)` and `FloatMax(10)` | `CHECK (risk_score BETWEEN 0 AND 10)` |
| `isInternetFacing` | bool | none | |
| `tags` | string list | none | `text[]`, no stated bound |
| `openPorts` | int list | `IntMin(1)` and `IntMax(65535)` | `integer[]`; the port range is general networking knowledge, not stated in the repo |

`description` is not in the schema (free text, no use case yet). Every field lists its `Ops` explicitly; see the file for the exact lists. `Limits` is not set, so the package defaults apply (section 5).

## 5. Limits

`Ops` is explicit because a wrong operator list changes what clients may do. Limits are different: every resource wants roughly the same safety caps, so `Limits` is optional and the defaults live in `validate`.

| Limit      | Default | Exceeding it                    |
| ---------- | ------- | ------------------------------- |
| `MaxBytes` | 4096    | the filter is rejected          |
| `MaxDepth` | 10      | the filter is rejected          |

Rules:

- Omit `Limits` entirely, or set only what differs. A field left at `0` takes its default, so `Limits{MaxBytes: 2048}` changes one cap and keeps the other.
- `0` therefore cannot mean "no limit". There is no way to disable a limit. Negative values are not validated; do not set them (a negative `MaxBytes` would reject every filter).
- Defaults are applied where limits are read, by one method, `Limits.WithDefaults()`. The schema itself is never rewritten.
- The defaults are package constants. Changing one changes every resource that did not override it, which is the point.
- There is no cap on the number of conditions or on list length beyond `MaxBytes`. At 4096 bytes that is roughly a few hundred conditions at most.

### No schema check

The schema is a plain value and nothing validates it when it is declared. A mistake in it (an empty `Ops` list, a rule on the wrong kind) shows up only when a client filters on that field. An earlier design had a `Schema.Check()` for this; it was removed to keep the package small. Section 11 covers the test that replaces it, and section 12 lists the trade-off.

Two more checks belong in a test because they involve other packages:

- every key in `AssetFilter.Fields` has an entry in the repository's asset column map, and every filterable column key exists in the schema;
- the keys are all real `AssetField` constants (guaranteed by the type, but a test also catches a constant added to `Fields` with no column).

## 6. One request, end to end

```
GET /api/v1/assets?filter=<url-encoded json>
```

### A valid filter

```json
{
  "and": [
    { "field": "criticality", "op": "gte", "value": 3 },
    { "field": "assetType", "op": "in", "value": ["server", "database"] }
  ]
}
```

`validate.ParseJSON(raw, domain.AssetFilter)` does everything in one call. It decodes the text into plain Go values (the number `3` stays as text, so large integers are not rounded), then walks them once against the schema and builds the typed `filter.Expr` as it goes:

- the root is an object with `and`, a non-empty array of two nodes;
- `criticality`: found; `gte` is in `Ops`; `3` fits `KindInt` and becomes `filter.Int(3)`; `IntMin(1)` and `IntMax(5)` pass;
- `assetType`: found; `in` is in `Ops`; the value is a list; each item becomes `filter.Str`; the length rule passes for each.

It returns the `filter.Expr`. Printed with the existing `String()` method:

```
And
    Cond: criticality  gte  number(3)
    Cond: assetType  in  list[ string(server), string(database) ]
```

### An invalid filter

```json
{
  "and": [
    { "field": "criticality", "op": "gte", "value": 16 },
    { "field": "riskscor", "op": "gt", "value": 5 }
  ]
}
```

`ParseJSON` stops at the first failed check and returns `validate.ErrInvalidFilter`. The handler answers a 400:

```json
{ "error": "failed to parse and validate filter" }
```

The response does not say which of the problems it was, or that there were two. The same body comes back for every rejected filter.

### What is rejected

| Input                                                      | Result   |
| ---------------------------------------------------------- | -------- |
| `{"and": [` (truncated), trailing data, or a value over 4 KB | rejected |
| `{}`, an extra key, or `and` and `or` in one object        | rejected |
| `{"and":[]}`                                               | rejected |
| nesting deeper than 10 levels                              | rejected |
| `{"field":"metadata", ...}` (not in the schema)            | rejected |
| `{"field":"owner","op":"like","value":"x"}` (unknown op)   | rejected |
| `{"field":"assetType","op":"gt","value":"server"}` (op not allowed for the field) | rejected |
| `{"field":"owner","op":"empty","value":"x"}`               | rejected |
| `{"field":"owner","op":"eq"}` (missing value)              | rejected |
| `{"field":"criticality","op":"in","value":3}` (not a list) | rejected |
| `{"field":"criticality","op":"eq","value":3.5}` or `"3"`   | rejected |
| `{"field":"criticality","op":"gte","value":16}` (rule)     | rejected |
| `{"field":"owner","op":"empty"}`                           | accepted |
| `{"field":"owner","field":"x",...}` (duplicate key)        | accepted: the JSON decoder keeps the last value, see section 12 |

## 7. Handler wiring

The handler does not interpret rules. It passes the resource's schema to a shared helper.

```go
func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
    f, err := helpers.ParseFilter(r, domain.AssetFilter)
    if err != nil {
        httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    page, err := h.service.List(r.Context(), domain.ListParams{Filter: f})
    // ...
}
```

```go
func ParseFilter[F ~string](r *http.Request, schema validate.Schema[F]) (filter.Expr, error) {
    raw := httpx.QueryParam[string](r, pFilter)
    if strings.TrimSpace(raw) == "" {
        return nil, nil
    }
    return validate.ParseJSON(raw, schema)
}
```

Every error from `ParseJSON` is the client's mistake, so the handler answers all of them with a 400. `httpx.FieldErrors` is not used: it is for struct-tag validation of a request body, and a filter problem has no struct field.

When the DSL exists, `ParseFilter` chooses between `validate.ParseJSON` and `validate.ParseDSL` from the `filterType` param. Nothing else in the handler changes.

The service receives `domain.ListParams` whose `Filter` is a `filter.Expr`; nil means no filter. The type does not prove the tree was validated. That rests on every handler going through `ParseFilter`.

`httpx.QueryParam[string]` returns `""` for a missing parameter, which is exactly "no filter". It also returns `""` if the value is empty, which is also "no filter". It cannot tell those apart, which is fine here.

## 8. Repository use

The repository owns the column mapping, keyed by the same typed names:

```go
var assetColumns = map[domain.AssetField]string{
    domain.AssetID:               "id",
    domain.AssetName:             "name",
    domain.AssetOwner:            "owner",
    domain.AssetType:             "asset_type",
    domain.AssetCriticality:      "criticality",
    domain.AssetRiskScore:        "risk_score",
    domain.AssetIsInternetFacing: "is_internet_facing",
    domain.AssetTags:             "tags",
    domain.AssetOpenPorts:        "open_ports",
}
```

```go
func Where[F ~string](expr filter.Expr, cols map[F]string) (string, []any, error)
```

Inside `Where`, for each `filter.Cond`: `col, ok := cols[F(c.Field)]`. A missing key returns an error (a programming mistake caught by the column-map test, never user input). The column text comes only from `cols`; every value goes into the args slice. SQL shapes per operator are in `filter.md` section 7.

## 9. A second resource with different rules

Hypothetical, to show that nothing in `pkg/filter` changes. There is no `Finding` resource in this repo today.

```go
type FindingField string

const (
    FindingSeverity FindingField = "severity"
    FindingStatus   FindingField = "status"
    FindingAsset    FindingField = "asset"
)

var FindingFilter = validate.Schema[FindingField]{
    Fields: map[FindingField]validate.Field{
        FindingSeverity: {
            Kind:  filter.KindInt,
            Ops:   []filter.Op{filter.OpEq, filter.OpGte, filter.OpLte},
            Rules: []filter.Rule{filter.IntMin(1), filter.IntMax(10)},
        },
        FindingStatus: {
            Kind:  filter.KindString,
            Ops:   []filter.Op{filter.OpEq, filter.OpIn},
            Rules: []filter.Rule{filter.OneOf("open", "resolved", "ignored")},
        },
        FindingAsset: {
            Kind:  filter.KindString,
            Ops:   []filter.Op{filter.OpEq, filter.OpContains},
            Rules: []filter.Rule{filter.MinLen(2), filter.MaxLen(100)},
        },
    },
    Limits: validate.Limits{MaxBytes: 2048, MaxDepth: 6},
}
```

Same kind of field (`Kind` int), different bounds (`1..10` against `0..15`), different operators, two limits overridden, and `MinLen(2)` on a `contains` field to avoid very expensive substring scans.

## 10. Changing a schema

| Change                                           | Edit                                                                                                                            |
| ------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| Add a filterable field                           | Add the constant in `domain`, add a `Fields` entry, add a column in the repository map. The column-map test fails if you forget |
| Stop filtering on a field                        | Remove the `Fields` entry. Clients using it get an `unknown field` error                                                                 |
| Change a bound or enum                           | Edit the rule. No other file changes                                                                                            |
| Allow another operator                           | Add it to that field's `Ops`. The repository must already support the operator for that field's type                            |
| New kind of constraint used by several resources | Add a rule to `pkg/filter/rule.go`. One new type, no changes to existing schemas                                             |
| Constraint used by one resource                  | A function of type `filter.Rule` in that resource's package                                                                                        |

## 11. Tests

- **Parsing and validation:** table tests over one fake schema, calling `ParseJSON` directly. One case per row of the section 6 table, asserting that it is accepted or fails with `ErrInvalidFilter`.
- **Each resource:** one test that sends a valid filter for every field and every operator listed in its schema, and checks it parses. This replaces a schema check: it catches an empty `Ops`, a rule applied to the wrong kind, and an operator the field cannot handle.
- **Column map:** a test that the resource's schema keys match the repository column map.
- **Wiring:** per resource, one valid and one invalid filter through the handler, to confirm the right schema is passed.

## 12. Open points

1. **Generics.** `Schema[F ~string]` for typed keys, or plain `map[string]Field`? Recommendation: generic, for compile-time typos and a shared key type with the column map.
2. **`empty` on non-nullable columns.** `owner` is nullable (`*string`), `name` is not. Nothing stops a schema from allowing `empty` on `name`. Option: add an explicit `Nullable bool` to `Field` and reject `empty`/`nempty` during the walk unless it is set.
3. **Numeric rule names.** `IntMin`, `IntMax`, `FloatMin` and `FloatMax` replace the earlier `Between`. A range is both rules, and a one-sided bound is just one. Naming is open.
4. **Default values.** The defaults in section 5 (4 KB, depth 10) are the numbers from the earlier design, not measured. Confirm or adjust.
5. **Schema mistakes surface at request time.** With no `Schema.Check()`, a bad schema is found by the per-resource test (section 11) or by the first request that touches the field. If a mistake ever ships, bring the check back; the design for it is in `backend/tmp/validate_check.go`.
6. **Duplicate JSON keys.** The JSON decoder keeps the last value, so `{"field":"a","field":"b",...}` is read as field `b`. An earlier design rejected duplicates. It matters only if something upstream (a proxy, a WAF) reads the first value.
7. **Removed limits.** Condition count and list length are no longer capped beyond `MaxBytes`. If a query with hundreds of `OR` branches or a very long `IN` list becomes a database problem, add the caps back.
8. **Time fields** are not in the schema yet (`filter.md` Q5).
9. **Error detail.** `ParseJSON` returns one generic `ErrInvalidFilter`, so a client cannot tell which condition failed or why. The detailed versions are parked in `backend/tmp/` (`validate_json_v3.go`, `validate_json_v2.go`). Decide the wording and shape later (`filter.md` Q6).
