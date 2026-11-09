# List Filtering

Status: implemented up to the handler. `pkg/filter` has the AST, and `pkg/filter/validate` has `ParseJSON` and the schema types. `AssetFilter`, `helpers.ParseFilter` and the 400 response in `AssetHandler.List` are wired. Not built: `ParseDSL`, function values, the SQL builder, sort, cursor and the spec endpoints, so a valid filter is parsed but does not yet reach the service or the query. Items marked **Open** need a decision (section 14).

This document replaces `filter-design.md`, `plan.md` and `filter-validation.md` (now in `backend/tmp/`).

## 1. Decisions

| Topic                 | Decision                                                                                                                | Status        |
| --------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------------- |
| Scope                 | Filter picks rows only. Sort, limit and pagination are separate query params                                            | Decided       |
| Query param           | `filter` (constant `dto.ParamFilter` already exists). The older PRD used `q`; not adopted                               | Decided       |
| First format          | Strict JSON, URL-encoded. Unquoted keys such as `{and:[...]}` are not valid JSON and are rejected                       | **Open** (Q1) |
| DSL (Jira-style text) | Deferred. Both formats must produce the same AST, so adding it later changes no downstream code                         | **Open** (Q2) |
| One AST               | `pkg/filter` AST is the only shape the service and repository see. It has no SQL, no columns, nothing resource-specific | Decided       |
| Resource rules        | Each resource declares a `Schema` (data). `pkg/filter` never imports a resource                                         | Proposed      |
| Validation            | One subpackage, `pkg/filter/validate`, separate from the AST. Returns a plain `filter.Expr`, nil when there is no filter | Proposed      |
| Entry points          | `validate.ParseJSON(raw, schema)` now, `validate.ParseDSL(raw, schema)` later. One call: parse and validate together    | Decided       |
| Internal structure    | Single pass: decode to plain Go values, then one walk against the schema that checks and builds `filter.Expr`                     | Decided       |
| Errors                | Fail-fast. One error, the first found, never a list                                                                     | Decided       |
| Strictness            | Unknown fields, keys, operators or value types are a 400. Nothing is ignored or defaulted                               | Decided       |
| SQL safety            | Column names come only from a repository map. Values are always bound parameters                                        | Decided       |
| Not supported (v1)    | Cross-resource joins, filtering on `jsonb` fields (`metadata`, `vulnerabilities`), history operators, full-text search  | Decided       |

## 2. Request and JSON format

```
GET /api/v1/assets?filter=<url-encoded json>&sort=riskScore:desc&limit=20&cursor=<token>
```

Missing or empty `filter` means no filter, not an error.

```json
{
  "and": [
    { "field": "criticality", "op": "gte", "value": 3 },
    {
      "or": [
        { "field": "owner", "op": "in", "value": ["alice", "jason"] },
        { "field": "owner", "op": "empty" }
      ]
    }
  ]
}
```

| Node | JSON                                                                                       |
| ---- | ------------------------------------------------------------------------------------------ |
| And  | `{"and": [node, ...]}`                                                                     |
| Or   | `{"or": [node, ...]}`                                                                      |
| Not  | `{"not": node}`                                                                            |
| Cond | `{"field": "<name>", "op": "<op>", "value": <value>}`; no `value` for `empty` and `nempty` |

Rules:

- A node has exactly one of `and`, `or`, `not`, `field`. Extra keys are rejected. Duplicate keys are not detected; the JSON decoder keeps the last one.
- `a and b and c` is one `And` with three children. Parentheses are not nodes.
- `not in` is a `Cond` with `nin`. A `Not` node only comes from `{"not": ...}`.
- Functions are written `{"func": "currentUser"}` (Open, Q3).

### Operators

From `pkg/filter/op.go`. The AST and JSON use the names; the DSL, if built, maps symbols to them.

| Name                   | Meaning                  | DSL symbol                 | Takes   |
| ---------------------- | ------------------------ | -------------------------- | ------- |
| `eq` `ne`              | equal, not equal         | `=` `!=`                   | scalar  |
| `gt` `gte` `lt` `lte`  | comparison               | `>` `>=` `<` `<=`          | scalar  |
| `in` `nin`             | in list, not in list     | `in [...]`, `not in [...]` | list    |
| `contains` `ncontains` | substring, no substring  | `~`, `!~`                  | string  |
| `empty` `nempty`       | null or empty, not empty | `is empty`, `is not empty` | nothing |

### Values

From `pkg/filter/value.go`: `Str`, `Int`, `Float`, `Bool`, `Time`, `Func`, `List`. `Time` takes an RFC 3339 string; see `filter-column-types.md`.

## 3. Pipeline and entry points

```
filter string (query param)
   │
   ▼
validate.ParseJSON(raw, schema)        one call from the outside
   │  decode JSON into plain Go values (maps, slices, json.Number)
   │  one walk against the schema: shape, field, operator, value, rules
   │
   ├── any failure → validate.ErrInvalidFilter → 400
   ▼
filter.Expr (validated)
   │
   ▼
service(ListParams{Filter: Expr, ...})
   │
   ▼
repository       field → column map → parameterised WHERE
```

Entry points, both in package `validate`:

| Function                 | Input     | Status        |
| ------------------------ | --------- | ------------- |
| `ParseJSON(raw, schema)` | JSON text | v1            |
| `ParseDSL(raw, schema)`  | DSL text  | deferred (Q2) |

Both return `(filter.Expr, error)` and stop at the first error.

`ParseJSON` is a single pass. It decodes the text with `encoding/json` into plain values, keeping numbers as `json.Number` so large integers are not rounded, then one recursive walk checks each node against the schema and builds the typed `filter.Expr` as it goes. Because the walk knows the schema field's kind, a number becomes `Int` or `Float` directly, so no untyped intermediate form of the AST is needed. When the DSL is built it can either produce the same plain-value shape and reuse the walk, or use its own visitor; that is decided then.

| Layer                    | Job                                                                                |
| ------------------------ | ---------------------------------------------------------------------------------- |
| `pkg/filter`             | AST types, operators, values, the built-in value rules, printing. No parsing        |
| `pkg/filter/validate`    | `Schema`, `Field`, `Limits`, `ParseJSON`, later `ParseDSL`                       |
| `internal/domain`        | Per-resource `Schema` next to the field constants                                  |
| `transport/http/helpers` | `ParseFilter(r, schema)`: read the param, call the Parse function, map the error   |
| Handler                  | Pass the resource schema, return 400 on error, map the result to the response DTO  |
| Service                  | Receives a validated `filter.Expr`; applies business rules                         |
| Repository               | Maps fields to columns, builds SQL                                                 |

`validate` imports `filter`, never the reverse. `ParseJSON` returns a plain `filter.Expr`. Returning the interface is deliberate: the root of a filter can be an `And`, `Or`, `Not` or `Cond`, so there is no single concrete type to return (the same shape as `go/ast.Expr`). The interface is sealed by an unexported method, so only the AST types in `pkg/filter` can implement it. The trade-off is that the type does not prove the tree was validated, so the service and repository rely on every handler going through `helpers.ParseFilter`. `domain.ListParams.Filter` is a `filter.Expr`, and nil means no filter.

### Folder structure

```
backend/
├── pkg/filter/
│   ├── ast.go  ast_print.go  op.go  value.go   existing: AST only
│   ├── rule.go                                 Rule type and built-in rules
│   └── validate/
│       ├── schema.go           Schema[F], Field, Limits, Limits.WithDefaults
│       ├── json.go             ParseJSON: decode and walk
│       ├── dsl.go              ParseDSL (later)
│       ├── internal/dslparser/ ANTLR-generated parser (later)
│       └── *_test.go           parked in backend/tmp for now
├── grammar/Filter.g4                           later, shared with the frontend
└── internal/
    ├── domain/
    │   ├── asset.go            existing: AssetField constants
    │   ├── asset_filter.go     the AssetFilter schema
    │   └── param.go            existing: ListParams.Filter is a filter.Expr
    ├── repository/
    │   ├── asset.go            existing
    │   ├── asset_columns.go    new: asset field → column map
    │   └── sqlfilter/where.go  new: filter.Expr + column map → WHERE and args
    └── transport/http/
        ├── helpers/filter.go   ParseFilter
        ├── helpers/param.go    existing stub: ParseListParams will call ParseFilter
        ├── handler/asset.go    existing: calls helpers.ParseFilter
        └── dto/constant.go     existing: ParamFilter
```

Files under `validate/`, `domain/asset_filter.go` and `helpers/filter.go` exist. The repository files and `dsl.go` are proposed, and their names are suggestions.

## 4. Schema (per resource, plain configuration)

A schema is a plain value declared per resource in `internal/domain`. It is the single source of truth for what is filterable: the allowed fields, each field's kind, its operators (always listed explicitly, no defaults) and its value rules, plus optional limits. It has no constructor and no behaviour. The functions in `validate` take it as an argument and read it each time.

The full definition, rules, the asset schema and a request traced end to end are in `filter-schema.md`. That document is the reference for the schema; this one does not repeat it.

## 5. What `ParseJSON` checks

It stops at the first failed check and returns `validate.ErrInvalidFilter`. The checks:

| #   | Check                                                                                                                                   |
| --- | --------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | Raw size within limit                                                                                                                   |
| 2   | Valid JSON, one value, no trailing data                                                                                                 |
| 3   | Each node is an object with exactly one of `and`, `or`, `not` or `field`+`op`[+`value`], no extra keys; `and`/`or` are non-empty arrays |
| 4   | Nesting depth within limit                                                                                                              |
| 5   | Field exists in the schema                                                                                                              |
| 6   | Operator is known and allowed for the field                                                                                             |
| 7   | Value shape fits the operator: none for unary, list for `in`/`nin`, single otherwise                                                    |
| 8   | Value coerced to the field kind                                                                                                         |
| 9   | Every value (and list item) passes the field's `Rules`                                                                                  |

Coercion: numbers are read as `json.Number` so large ints are not rounded through `float64`.

| Field kind    | JSON                                         | Result                          |
| ------------- | -------------------------------------------- | ------------------------------- |
| Int           | `7`                                          | `Int(7)`                        |
| Int           | `7.5`, `7.0`                                 | rejected (must be an integer)   |
| Float         | `7` or `7.5`                                 | `Float`                         |
| String / Bool | string / bool                                | `Str` / `Bool`                  |
| any           | wrong JSON type, e.g. `"7"` for an Int field | rejected, never silently converted |

### Limits (defaults, overridable per schema)

| Limit           | Default |
| --------------- | ------- |
| Raw filter size | 4 KB    |
| Nesting depth   | 10      |

There is no cap on the number of conditions or on the length of an `in` list beyond the size limit. Proxies commonly cap the request line near 8 KB, so a filter over 4 KB is already risky once URL-encoded.

### Errors

`ParseJSON` returns one error value, `validate.ErrInvalidFilter`, whose message is `failed to parse and validate filter`, for every failure. It does not say which check failed or where in the filter. The exact messages are decided later (Q6).

Earlier versions that did report detail are parked in `backend/tmp/` as the starting point for adding it back: `validate_json_v3.go` returns plain messages that start with the JSON path (`and[0].value: criticality must be at most 5`), and `validate_json_v2.go` with `validate_error_v2.go` has an error type with a path, a field and a code.

Every error from `ParseJSON` is the client's mistake, because the function does no I/O, so a handler can answer any of them with a 400.

## 6. Handler wiring

```go
func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
    f, err := helpers.ParseFilter(r, domain.AssetFilter)
    if err != nil {
        httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    page, err := h.service.List(r.Context(), domain.ListParams{Filter: f /* ... */})
    // ...
}
```

`ParseFilter` reads the `filter` param, returns a nil `filter.Expr` when it is missing or blank, and otherwise returns whatever `validate.ParseJSON` returns. The handler answers any error with a 400 whose body is `{"error": "<the error message>"}`, which today is always `{"error": "failed to parse and validate filter"}`. The shape of the body is not standardised across the API yet (Q6).

`httpx.FieldErrors` is not used for filters. It is what `DecodeAndValidate` returns for struct-tag validation of a request body, where the problem belongs to a named struct field. A filter problem has no struct field.

Once the DSL exists it picks `ParseJSON` or `ParseDSL` from the `filterType` param (`helpers/param.go` already defines the name, and `domain.FilterType` already has `json` and `dsl`), so both stay. `helpers.ParseListParams` (currently a stub) is the natural caller, alongside sort, limit and cursor.

## 7. AST to SQL (repository)

The repository walks the validated `filter.Expr` and builds a `WHERE` clause. It has a `Columns` map (field name → column) and an args slice. Column names come only from that map; values only go into args.

| Filter                          | SQL                                                                 |
| ------------------------------- | ------------------------------------------------------------------- |
| `riskScore gte 7`               | `risk_score >= $1`                                                  |
| `assetType in [a, b]`           | `asset_type = ANY($1)`                                              |
| `assetType nin [a, b]`          | `asset_type <> ALL($1)`                                             |
| `tags in [a, b]` (array field)  | `tags && $1`                                                        |
| `tags nin [a, b]` (array field) | `NOT (tags && $1)`                                                  |
| `name contains web`             | `name ILIKE '%' \|\| $1 \|\| '%'`, with `%` `_` `\` escaped in `$1` |
| `owner empty`                   | `owner IS NULL` (plus `= ''` for strings)                           |
| `and` / `or` / `not`            | `(a AND b)` / `(a OR b)` / `NOT (a)`                                |

Whether `contains` needs a minimum length to avoid `ILIKE '%a%'` scans is a product and performance call (Q7).

## 8. Sort, limit, cursor

Not part of the filter, but they share the request and the schema's field list.

- `sort=field:order[,field:order]`, at most 3, only fields marked sortable, resource default when missing. A tiebreaker (unique column) is always appended. NULLs sort last.
- `limit` defaults to `DefaultLimit` (10), capped at `MaxLimit` (100). Fetch `limit+1` rows to know if there is a next page without `COUNT(*)`.
- Cursor: opaque base64 JSON holding the last row's sort values and a hash of the validated filter and sort. A cursor used with a different filter or sort is a 400. Keyset condition: one `OR` branch per sort column; nullable sort columns need an extra branch for NULLs. Each non-default sort order needs its own index to stay fast.

Sortable flags are not in the `Schema` above yet; either add `Sortable` to `Field` or keep a separate sort spec per resource (decide when sort is built).

## 9. Spec endpoints (for frontend autocomplete)

Needed only if the frontend gets a search bar.

- `GET /api/v1/<resource>/filter-spec`: fields, types, allowed operators, whether values are suggestible, allowed functions. Built from the same `Schema`, so the UI never hard-codes fields.
- `GET /api/v1/<resource>/filter-values?field=<name>&search=<prefix>&limit=<n>`: distinct values for a field marked suggestible. Same authorization and data scoping as the list endpoint. `limit` default 20, max 50. Needs an index or lookup table on large tables.

This requires `Schema` to expose enough metadata (kind, ops, suggest flag, rule hints such as `OneOf` values and `Min`/`Max` bounds). Keep that in mind when finalising `Rule`: a rule that can describe itself makes the spec endpoint free.

## 10. DSL (deferred)

Kept so the decision is not lost. Do not build until Q2 is answered.

- Jira-style text, e.g. `assetType in ['server', 'database'] and (riskScore >= 7 or isInternetFacing = true) and tags not in ['retired']`. Keywords are case-insensitive; field names are case-sensitive.
- ANTLR 4, one grammar (`grammar/Filter.g4`), generating a Go parser (backend) and a TypeScript parser (frontend, with `antlr4-c3` for completion).
- Precedence: `not` binds tightest, then `and`, then `or`. Parentheses only shape the tree.
- The entry point is `validate.ParseDSL(raw, schema)`. Its parser code lives in `validate/internal/dslparser`. It must end in the same typed `filter.Expr` and apply the same schema checks, either by converting its parse tree to the plain-value shape `ParseJSON` walks, or by sharing the per-condition check. The visitor does no SQL and no field lookups of its own.
- The grammar contains no field names or resource concepts. If adding a column ever needs a grammar edit, the design has leaked.
- `NOT` is a separate token in `NOT IN`, `NOT CONTAINS`, `IS NOT EMPTY` (multi-word tokens break completion).
- Guard against parser panics with `recover` and fuzz the parser.
- The browser parser is for hints only; the backend always parses and validates again.
- Pin the ANTLR tool version together with both runtimes. Unverified: which TypeScript runtime the current `antlr4-c3` supports.

## 11. Example filters (test cases)

```json
{"field": "assetType", "op": "eq", "value": "server"}
{"field": "tags", "op": "in", "value": ["production", "pci"]}
{"field": "assetType", "op": "nin", "value": ["laptop"]}
{"field": "owner", "op": "empty"}
{"not": {"field": "assetType", "op": "eq", "value": "laptop"}}
{"and": [
  {"field": "assetType", "op": "in", "value": ["server", "database"]},
  {"or": [
    {"field": "criticality", "op": "gte", "value": 4},
    {"field": "isInternetFacing", "op": "eq", "value": true}
  ]}
]}
```

Printed AST for the last one (`ast_print.go`):

```
And
    Cond: assetType  in  list[ string(server), string(database) ]
    Or
        Cond: criticality  gte  number(4)
        Cond: isInternetFacing  eq  bool(true)
```

If the DSL is built, each DSL case and its JSON form must give the same AST; test that directly.

## 12. Tests

Table-driven tests in `pkg/filter/validate` use a small fake schema, not a real resource, which keeps the package provably independent.

- One case per row of the section 5 table, asserting that parsing fails with `ErrInvalidFilter`.
- Int field against `IntMin(1)` and `IntMax(5)`: `3`, `3.0`, `3.5`, `"3"`, `0`, `6`.
- Unary operators with and without a value; list operators with a scalar and the reverse.
- Unknown field, field not in schema.
- One test per resource that sends a valid filter for every field and operator in its schema. It stands in for a schema check, catching an empty `Ops`, a rule on the wrong kind and an operator the field cannot handle.
- Extra keys, empty group, deep nesting, oversized input.
- Round trip: valid JSON → `filter.Expr` → `String()` equals the expected tree.
- Repository: SQL and args for every operator, including `contains` escaping and array fields.
- Handler tests per resource only check that the right schema is wired (one valid and one invalid filter).

## 13. Adding a resource and build order

New list API:

1. Field constants and `Schema` in `internal/domain`.
2. `Columns` map in its repository.
3. Call `helpers.ParseFilter` with the schema in its list handler.
4. (If autocomplete exists) register `filter-spec` and `filter-values`.

Nothing in `pkg/filter` changes.

Build order:

1. Agree on the open questions, especially Q1, Q2, Q5.
2. `filter.Rule` and the built-in rules; `validate`: `Schema`, `Field` and `Limits` types.
3. `ParseJSON`: decode, then one walk against the schema.
4. Tests for `ParseJSON`: one case per check.
5. `helpers.ParseFilter`, `AssetFilter`, wiring in `AssetHandler.List`.
6. Repository SQL builder.
7. Sort and cursor.
8. Spec endpoints and DSL, if wanted.

## 14. Open questions

1. **Query format.** Strict JSON (recommended) or a relaxed parser for `{and:[...]}`?
2. **DSL.** Still planned? If not, drop `domain.FilterType`, the `filterType` param and section 10.
3. **Functions.** Need `currentUser()` style values in v1? Recommendation: reject all `Func` until a resource needs one.
4. **Group size.** Minimum children for `and`/`or`: 1 (lenient, easier for programmatic clients) or 2?
5. **Time fields.** `lastSeenAt`, `createdAt`, `updatedAt` need a time kind and a decision on relative dates (`-7d`).
6. **Error detail and envelope.** `ParseJSON` returns one generic error and the 400 body is `{"error": "failed to parse and validate filter"}`. Decide later how much a filter error says (path, reason, code) and what the standard 400 body looks like. `httpx.FieldErrors` is used only for body validation.
7. **`contains` minimum length.** Add one to avoid expensive scans?
8. **Schema location.** Proposal: `internal/domain` next to the field constants.
9. **Index guard.** The PRD proposed a test that fails when a filterable column has no index. Worth adding once there are real tables with volume.
10. **Role-based visibility.** The PRD proposed per-role field visibility. Not needed until there is a requirement; `Schema` can be wrapped per request later.
