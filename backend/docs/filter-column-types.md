# Filtering Timestamp Columns

Status: `pkg/filter` and the domain schema are built. The repository SQL (section 5) is not built yet. Builds on `filter.md` and `filter-schema.md`.

## 1. Scope

| Column type                       | Asset columns                              | Status               |
| --------------------------------- | ------------------------------------------ | -------------------- |
| uuid, string, int, float, bool    | `id`, `name`, `criticality`, …             | already filterable   |
| `text[]`, `integer[]`             | `tags`, `open_ports`                       | already filterable   |
| `timestamptz`                     | `last_seen_at`, `created_at`, `updated_at` | **this document**    |
| `jsonb` object / array of objects | `metadata`, `vulnerabilities`              | deferred (section 7) |

## 2. Decisions

| Topic           | Decision                                                                                                    |
| --------------- | ----------------------------------------------------------------------------------------------------------- |
| Value format    | RFC 3339 string, e.g. `"2026-11-01T00:00:00Z"`. Fractional seconds and offsets (`+05:30`) are accepted      |
| Relative times  | Not supported (`now - 7d`). See section 8                                                                   |
| Time rules      | None. A range check has no business meaning: `lastSeenAt lt 1990-01-01` is valid and returns no rows        |
| Where SQL lives | In each service's repository, not in `pkg/filter`. The AST is the contract; storage decides how to query it |

## 3. `pkg/filter` changes

**`value.go`**: one kind and one value type, defined like the others.

```go
KindTime Kind = "time"

type Time time.Time

func (Time) Kind() Kind       { return KindTime }
func (t Time) String() string { return "time(" + time.Time(t).Format(time.RFC3339Nano) + ")" }
func (Time) isValue()         {}
```

**`validate/json.go`**: one case in `coerce`. A value that is not an RFC 3339 string is rejected like every other coerce failure.

```go
case filter.KindTime:
    if s, ok := raw.(string); ok {
        if t, err := time.Parse(time.RFC3339, s); err == nil {
            return filter.Time(t), true
        }
    }
```

## 4. Domain schema (`internal/domain/asset.go`)

| Field        | Kind | Ops                        | Why                                                 |
| ------------ | ---- | -------------------------- | --------------------------------------------------- |
| `lastSeenAt` | time | gt gte lt lte empty nempty | nullable: an asset that was never seen has no value |
| `createdAt`  | time | gt gte lt lte              | never null                                          |
| `updatedAt`  | time | gt gte lt lte              | never null                                          |

`eq`, `ne`, `in` and `nin` are not offered: matching an exact instant is not a real use case, and ranges cover it.

Examples:

```json
{"field": "lastSeenAt", "op": "lt", "value": "2026-11-01T00:00:00Z"}

{"and": [
  {"field": "createdAt", "op": "gte", "value": "2026-01-01T00:00:00Z"},
  {"field": "createdAt", "op": "lt",  "value": "2026-04-01T00:00:00+05:30"}
]}

{"field": "lastSeenAt", "op": "empty"}
```

Rejected with a 400: `"2026-11-01"` (no time), `"yesterday"`, `1733000000` (number), and any operator not in the table.

## 5. Repository SQL (not built)

The repository (`internal/repository/postgres`) walks `filter.Expr` and builds the `WHERE` clause, as `filter.md` section 7 describes. For time values:

| Filter                               | SQL                        | Arg                             |
| ------------------------------------ | -------------------------- | ------------------------------- |
| `lastSeenAt lt 2026-11-01T00:00:00Z` | `last_seen_at < ?`         | `time.Time(v)` of `filter.Time` |
| `lastSeenAt empty`                   | `last_seen_at IS NULL`     |                                 |
| `lastSeenAt nempty`                  | `last_seen_at IS NOT NULL` |                                 |

The arg is a `time.Time`, so the driver sends a real timestamp and Postgres compares instants, whatever offset the client used.

## 6. Files

| File                           | Change                                         | Status    |
| ------------------------------ | ---------------------------------------------- | --------- |
| `pkg/filter/value.go`          | `KindTime`, `Time`                             | done      |
| `pkg/filter/validate/json.go`  | `KindTime` case in `coerce`                    | done      |
| `internal/domain/asset.go`     | `lastSeenAt`, `createdAt`, `updatedAt` entries | done      |
| `internal/repository/postgres` | `filter.Time` → `time.Time` arg in the walker  | not built |

## 7. jsonb (deferred)

Deferred until timestamps are done. Findings so far, for when it is picked up:

- Declaring every nested key in the schema does not scale: a new key in the data means a schema change.
- Tools that query dynamic JSON (PostgREST, Prisma, Stripe search, Elasticsearch `flattened`) accept any key path and take the type from the value or treat everything as text.
- Candidate design: declare the jsonb column once as open, validate path keys with a strict pattern and a depth limit, take the type from the value, and query with `jsonb_path_exists(col, path, vars)` so values stay bound. Not verified against Postgres yet.

## 8. Open questions

1. **Relative times.** `now - 7d` style values. `filter.md` Q3 recommends rejecting `Func` values until a resource needs one; this would be the first need.
