package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
)

type Field struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	MinLen   int      `json:"min_len,omitempty"`
	MaxLen   int      `json:"max_len,omitempty"`
	Values   []string `json:"values,omitempty"`
	Items    *Field   `json:"items,omitempty"`
	MinItems int      `json:"min_items,omitempty"`
	MaxItems int      `json:"max_items,omitempty"`
}

type Schema struct {
	Fields []Field `json:"fields"`
}

func LoadSchema(raw []byte) (Schema, error) {
	var schema Schema
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&schema); err != nil {
		return Schema{}, fmt.Errorf("parse schema: %w", err)
	}
	if len(schema.Fields) == 0 {
		return Schema{}, fmt.Errorf("schema needs at least one field")
	}
	seen := make(map[string]bool, len(schema.Fields))
	for i := range schema.Fields {
		if err := validateField(&schema.Fields[i], seen); err != nil {
			return Schema{}, err
		}
	}
	return schema, nil
}

func validateField(field *Field, seen map[string]bool) error {
	if field.Name == "" {
		return fmt.Errorf("field name is required")
	}
	if seen[field.Name] {
		return fmt.Errorf("duplicate field %q", field.Name)
	}
	seen[field.Name] = true
	return validateType(field)
}

func validateType(field *Field) error {
	switch field.Type {
	case "int", "float":
		if field.Min != nil && field.Max != nil && *field.Min > *field.Max {
			return fmt.Errorf("%s: min exceeds max", field.Name)
		}
	case "string":
		if field.MinLen < 0 || field.MaxLen < 0 {
			return fmt.Errorf("%s: lengths cannot be negative", field.Name)
		}
		if field.MaxLen > 0 && field.MinLen > field.MaxLen {
			return fmt.Errorf("%s: min_len exceeds max_len", field.Name)
		}
	case "bool":
	case "enum":
		if len(field.Values) == 0 {
			return fmt.Errorf("%s: enum needs values", field.Name)
		}
	case "array":
		if field.Items == nil {
			return fmt.Errorf("%s: array needs items", field.Name)
		}
		if field.Items.Type == "array" {
			return fmt.Errorf("%s: nested arrays are not supported", field.Name)
		}
		if field.MinItems < 0 || field.MaxItems < 0 {
			return fmt.Errorf("%s: item counts cannot be negative", field.Name)
		}
		if field.MaxItems > 0 && field.MinItems > field.MaxItems {
			return fmt.Errorf("%s: min_items exceeds max_items", field.Name)
		}
		if err := validateType(field.Items); err != nil {
			return fmt.Errorf("%s: %w", field.Name, err)
		}
	default:
		return fmt.Errorf("%s: unsupported type %q", field.Name, field.Type)
	}
	return nil
}

func Generate(schema Schema, count int, seed int64) ([]map[string]any, error) {
	if count < 1 || count > 10000 {
		return nil, fmt.Errorf("count must be between 1 and 10000")
	}
	rng := rand.New(rand.NewSource(seed))
	records := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		record := make(map[string]any, len(schema.Fields))
		for j := range schema.Fields {
			value, err := valueFor(&schema.Fields[j], rng)
			if err != nil {
				return nil, err
			}
			record[schema.Fields[j].Name] = value
		}
		records = append(records, record)
	}
	return records, nil
}

func valueFor(field *Field, rng *rand.Rand) (any, error) {
	switch field.Type {
	case "int":
		low, high := int64(0), int64(100)
		if field.Min != nil {
			low = int64(math.Ceil(*field.Min))
		}
		if field.Max != nil {
			high = int64(math.Floor(*field.Max))
		}
		if high < low {
			return nil, fmt.Errorf("%s: empty integer range", field.Name)
		}
		return low + rng.Int63n(high-low+1), nil
	case "float":
		low, high := 0.0, 1.0
		if field.Min != nil {
			low = *field.Min
		}
		if field.Max != nil {
			high = *field.Max
		}
		if high < low {
			return nil, fmt.Errorf("%s: empty float range", field.Name)
		}
		return low + rng.Float64()*(high-low), nil
	case "bool":
		return rng.Intn(2) == 1, nil
	case "enum":
		if len(field.Values) == 0 {
			return nil, fmt.Errorf("%s: enum needs values", field.Name)
		}
		return field.Values[rng.Intn(len(field.Values))], nil
	case "string":
		low, high := field.MinLen, field.MaxLen
		if low < 1 {
			low = 1
		}
		if high < low {
			high = low
		}
		length := low
		if high > low {
			length += rng.Intn(high - low + 1)
		}
		return randomString(rng, length), nil
	case "array":
		if field.Items == nil {
			return nil, fmt.Errorf("%s: array needs items", field.Name)
		}
		low, high := field.MinItems, field.MaxItems
		if low < 1 {
			low = 1
		}
		if high < 1 {
			high = 3
		}
		if high < low {
			high = low
		}
		length := low
		if high > low {
			length += rng.Intn(high - low + 1)
		}
		items := make([]any, 0, length)
		for i := 0; i < length; i++ {
			value, err := valueFor(field.Items, rng)
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		return items, nil
	default:
		return nil, fmt.Errorf("%s: unsupported type %q", field.Name, field.Type)
	}
}

func randomString(rng *rand.Rand, length int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	buf := make([]byte, length)
	for i := range buf {
		buf[i] = alphabet[rng.Intn(len(alphabet))]
	}
	return string(buf)
}
