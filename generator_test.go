package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const sampleSchema = `{
  "fields": [
    {"name": "id", "type": "int", "min": 1, "max": 5},
    {"name": "kind", "type": "enum", "values": ["new", "active"]},
    {"name": "tags", "type": "array", "items": {"type": "string", "min_len": 2, "max_len": 4}, "min_items": 1, "max_items": 2}
  ]
}`

func TestLoadSchemaRejectsDuplicateNames(t *testing.T) {
	_, err := LoadSchema([]byte(`{"fields":[{"name":"id","type":"int"},{"name":"id","type":"bool"}]}`))
	if err == nil {
		t.Fatal("expected duplicate field error")
	}
}

func TestGenerateIsRepeatable(t *testing.T) {
	schema, err := LoadSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatal(err)
	}
	first, err := Generate(schema, 4, 9)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate(schema, 4, 9)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same seed produced different records")
	}
}

func TestGenerateFieldBounds(t *testing.T) {
	schema, err := LoadSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatal(err)
	}
	records, err := Generate(schema, 20, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		id := record["id"].(int64)
		if id < 1 || id > 5 {
			t.Fatalf("id out of range: %d", id)
		}
		kind := record["kind"].(string)
		if kind != "new" && kind != "active" {
			t.Fatalf("unexpected kind: %s", kind)
		}
		tags := record["tags"].([]any)
		if len(tags) < 1 || len(tags) > 2 {
			t.Fatalf("tag count out of range: %d", len(tags))
		}
		for _, tag := range tags {
			text := tag.(string)
			if len(text) < 2 || len(text) > 4 {
				t.Fatalf("tag length out of range: %d", len(text))
			}
		}
	}
}

func TestRunWritesJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(path, []byte(sampleSchema), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{path, "--count", "2", "--seed", "7"}, &out); err != nil {
		t.Fatal(err)
	}
	var records []map[string]any
	if err := json.Unmarshal(out.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}
}

func TestRunRejectsBadCount(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--count", "0", "schema.json"}, &out); err == nil {
		t.Fatal("expected count error")
	}
}
