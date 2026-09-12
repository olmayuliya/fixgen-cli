package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	path := ""
	count := 1
	seed := int64(0)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--count":
			i++
			if i >= len(args) {
				return fmt.Errorf("--count needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 || n > 10000 {
				return fmt.Errorf("--count must be between 1 and 10000")
			}
			count = n
		case "--seed":
			i++
			if i >= len(args) {
				return fmt.Errorf("--seed needs a value")
			}
			n, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil {
				return fmt.Errorf("--seed must be an integer")
			}
			seed = n
		default:
			if path != "" {
				return fmt.Errorf("unexpected argument %q", args[i])
			}
			path = args[i]
		}
	}
	if path == "" {
		return fmt.Errorf("usage: fixgen schema.json --count 20 --seed 9")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	schema, err := LoadSchema(raw)
	if err != nil {
		return err
	}
	records, err := Generate(schema, count, seed)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(records)
}
