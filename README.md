# fixgen-cli

A small Go CLI for making repeatable fixture JSON from a compact schema file. It is useful when tests need believable payloads without checking in large samples.

## What it does

- Reads a schema made of named fields.
- Supports int, float, string, bool, enum, and array fields.
- Takes a seed so the same schema and seed produce the same records.
- Writes a JSON array to stdout.
- Uses only the Go standard library.

## Usage

```sh
go run . schema.json --count 20 --seed 9
```

A schema is a JSON object with a `fields` array. Each field needs a `name` and a `type`. Integer and float fields can set `min` and `max`. String fields can set `min_len` and `max_len`. Enum fields list `values`. Array fields provide one `items` schema plus optional `min_items` and `max_items`.

## Edge cases and limits

- Count must be between 1 and 10000.
- String lengths use min_len and max_len when set; max_len must not be below min_len.
- Arrays use one item schema and default to one to three items.
- Nested arrays are not supported.
- Unknown schema keys are rejected.

## Tests

```sh
go test ./...
```
