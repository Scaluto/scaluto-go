//go:build ignore

// Command generate-types regenerates types_generated.go from
// openapi/openapi.json.
//
// This is a small, purpose-built generator for Scaluto's OpenAPI 3.1
// document — not a general-purpose OpenAPI codegen tool. It understands
// exactly the subset of JSON Schema the spec actually uses ($ref, allOf,
// enum, const, nullable via `type: [T, "null"]`, arrays, objects,
// additionalProperties) and nothing more. If the spec starts using
// oneOf/anyOf/discriminators, extend schemaToGoType below rather than
// reaching for a dependency.
//
// A handful of request/response shapes are defined inline on a path
// operation rather than as a named entry under components.schemas (for
// example ConnectionTestResult, TestWebhookResult, DeleteWebhookResult,
// TriggerWorkflowRequest, UpdateBulkJobRequest). This generator only ever
// walks components.schemas, so those are never emitted here — they are
// hand-written directly in the matching resource file (connections.go,
// webhooks.go, workflows.go, bulk_jobs.go), exactly as the Node SDK defines
// the equivalent interfaces directly in its own resource files rather than
// in src/generated/schemas.ts.
//
// Usage:
//
//	go run ./scripts/generate-types.go
//	go generate ./...
//
// It only ever produces types — never resource methods. A genuinely new
// field or endpoint still needs matching hand-written support in the
// resource files (renders.go, templates.go, ...), added by hand following
// the pattern of the existing ones. After regenerating, review the diff:
// some types intentionally differ from a literal transcription of the spec
// for Go ergonomics (see the renames and shapeOverrides below, which exist
// for exactly the same reason the Node SDK's generator carries its own
// small RENAMES map) — reconcile those by hand rather than fighting the
// generator.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

type jsonSchema = map[string]any

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(thisFile))
	specPath := filepath.Join(root, "openapi", "openapi.json")
	outPath := filepath.Join(root, "types_generated.go")

	raw, err := os.ReadFile(specPath)
	if err != nil {
		log.Fatalf("reading spec: %v", err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]jsonSchema `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		log.Fatalf("parsing spec: %v", err)
	}

	names := make([]string, 0, len(spec.Components.Schemas))
	for name := range spec.Components.Schemas {
		switch {
		case strings.HasPrefix(name, "_ListOf_"), name == "_ListEnvelope":
			continue // represented generically by ListResponse[T], not a type of its own
		case name == "Metadata":
			continue // emitted as a named `type Metadata map[string]string` in the header, not a struct
		}
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	buf.WriteString(header)
	for _, name := range names {
		writeStruct(&buf, name, spec.Components.Schemas[name])
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		// Write the unformatted source anyway so it can be inspected/fixed —
		// matching "fail loudly, but don't destroy the attempt".
		_ = os.WriteFile(outPath, buf.Bytes(), 0o644)
		log.Fatalf("generated source did not gofmt cleanly: %v", err)
	}
	if err := os.WriteFile(outPath, formatted, 0o644); err != nil {
		log.Fatalf("writing %s: %v", outPath, err)
	}
	fmt.Printf("wrote %s (%d schemas)\n", outPath, len(names))
}

const header = `// Code generated — DO NOT EDIT.
//
// Generated from openapi/openapi.json by scripts/generate-types.go; run
// ` + "`go generate ./...`" + ` or ` + "`go run ./scripts/generate-types.go`" + ` to regenerate.
//
// This file contains only the request/response shapes defined by the
// OpenAPI spec's components.schemas — the wire format. It never contains
// hand-written logic: that lives in the resource files (renders.go,
// templates.go, ...) and the core transport (client.go, http.go,
// pagination.go, polling.go). If a field is missing or wrong, fix
// openapi/openapi.json upstream and regenerate; don't hand-edit this file.

package scaluto

import "time"

// Metadata is up to 20 string keys (<=40 characters), string values (<=500
// characters), attached to a render, template or asset. Never interpreted
// by Scaluto.
type Metadata map[string]string

// ListResponse is the envelope every paginated list endpoint returns.
type ListResponse[T any] struct {
	Object     string  ` + "`json:\"object\"`" + `
	Data       []T     ` + "`json:\"data\"`" + `
	HasMore    bool    ` + "`json:\"has_more\"`" + `
	NextCursor *string ` + "`json:\"next_cursor\"`" + `
}

`

// renames mirrors the Node SDK generator's own small RENAMES map: a
// schema name that would collide with something else this package already
// exports gets a different Go identifier.
var renames = map[string]string{
	"Error": "ErrorObject",
	// Collides with the handwritten generic pagination.Page[T], which every
	// list method actually returns — this one is a template's page, per the spec.
	"Page": "TemplatePage",
}

func goIdentifier(schemaName string) string {
	if renamed, ok := renames[schemaName]; ok {
		return renamed
	}
	return schemaName
}

var nonAlnum = regexp.MustCompile(`[^A-Za-z0-9]`)

func fieldName(jsonKey string) string {
	parts := strings.Split(nonAlnum.ReplaceAllString(jsonKey, "_"), "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "id":
			b.WriteString("ID")
		case "url":
			b.WriteString("URL")
		case "pdf":
			b.WriteString("PDF")
		case "html":
			b.WriteString("HTML")
		case "api":
			b.WriteString("API")
		case "csv":
			b.WriteString("CSV")
		case "http":
			b.WriteString("HTTP")
		default:
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

func refName(ref string) string {
	return strings.TrimPrefix(ref, "#/components/schemas/")
}

func listOfInner(name string) (string, bool) {
	const prefix = "_ListOf_"
	if strings.HasPrefix(name, prefix) {
		return strings.TrimPrefix(name, prefix), true
	}
	return "", false
}

// schemaToGoType renders a JSON Schema fragment as a Go type expression,
// recursing into nested object/array schemas (Go, like TypeScript, can
// express an inline object as an anonymous type — a struct literal here).
func schemaToGoType(schema jsonSchema) string {
	if schema == nil {
		return "any"
	}
	if ref, ok := schema["$ref"].(string); ok {
		name := refName(ref)
		if inner, isList := listOfInner(name); isList {
			return "ListResponse[" + goIdentifier(inner) + "]"
		}
		return goIdentifier(name)
	}
	if _, ok := schema["const"]; ok {
		return "string"
	}
	if _, ok := schema["enum"]; ok {
		return "string"
	}
	if allOf, ok := schema["allOf"].([]any); ok {
		// Rendered by writeStruct as embedding; as a type expression (e.g.
		// nested inline) fall back to the first ref's type.
		for _, part := range allOf {
			if m, ok := part.(jsonSchema); ok {
				if ref, ok := m["$ref"].(string); ok {
					return goIdentifier(refName(ref))
				}
			}
		}
		return "any"
	}

	switch t := schema["type"].(type) {
	case string:
		return primitiveGoType(t, schema)
	case []any:
		var nonNull string
		for _, v := range t {
			if s, _ := v.(string); s != "" && s != "null" {
				nonNull = s
			}
		}
		base := primitiveGoType(nonNull, schema)
		if strings.HasPrefix(base, "[]") || strings.HasPrefix(base, "map[") || strings.HasPrefix(base, "*") {
			return base
		}
		return "*" + base
	}

	if props, ok := schema["properties"].(jsonSchema); ok {
		return inlineStruct(props)
	}
	return "any"
}

func primitiveGoType(t string, schema jsonSchema) string {
	switch t {
	case "string":
		if schema["format"] == "date-time" {
			return "time.Time"
		}
		return "string"
	case "integer":
		return "int"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "array":
		items, _ := schema["items"].(jsonSchema)
		return "[]" + schemaToGoType(items)
	case "object":
		if props, ok := schema["properties"].(jsonSchema); ok {
			return inlineStruct(props)
		}
		if addl, ok := schema["additionalProperties"].(jsonSchema); ok {
			return "map[string]" + schemaToGoType(addl)
		}
		if b, ok := schema["additionalProperties"].(bool); ok && b {
			return "map[string]any"
		}
		return "map[string]any"
	default:
		return "any"
	}
}

func inlineStruct(props jsonSchema) string {
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("struct {\n")
	for _, k := range keys {
		fieldSchema, _ := props[k].(jsonSchema)
		fmt.Fprintf(&b, "%s %s `json:\"%s\"`\n", fieldName(k), schemaToGoType(fieldSchema), k)
	}
	b.WriteString("}")
	return b.String()
}

func writeStruct(buf *bytes.Buffer, name string, schema jsonSchema) {
	goName := goIdentifier(name)

	// A schema that is nothing but a $ref (the _ListOf_X family's own
	// top-level List schemas, e.g. RenderList -> _ListOf_Render) becomes a
	// type alias, not an empty struct.
	if ref, ok := schema["$ref"].(string); ok && len(schema) == 1 {
		refSchemaName := refName(ref)
		if inner, isList := listOfInner(refSchemaName); isList {
			fmt.Fprintf(buf, "type %s = ListResponse[%s]\n\n", goName, goIdentifier(inner))
		} else {
			fmt.Fprintf(buf, "type %s = %s\n\n", goName, goIdentifier(refSchemaName))
		}
		return
	}

	// A bare string enum (no properties/allOf) becomes a named string type
	// plus one constant per enum value, e.g. WorkflowTrigger.
	if t, _ := schema["type"].(string); t == "string" {
		if enumVals, ok := schema["enum"].([]any); ok && schema["properties"] == nil {
			fmt.Fprintf(buf, "type %s string\n\nconst (\n", goName)
			for _, v := range enumVals {
				s, _ := v.(string)
				fmt.Fprintf(buf, "%s%s %s = %q\n", goName, fieldName(s), goName, s)
			}
			buf.WriteString(")\n\n")
			return
		}
	}

	if allOf, ok := schema["allOf"].([]any); ok {
		fmt.Fprintf(buf, "type %s struct {\n", goName)
		for _, part := range allOf {
			m, ok := part.(jsonSchema)
			if !ok {
				continue
			}
			if ref, ok := m["$ref"].(string); ok {
				fmt.Fprintf(buf, "%s\n", goIdentifier(refName(ref))) // embedded
				continue
			}
			writeFields(buf, m)
		}
		buf.WriteString("}\n\n")
		return
	}

	fmt.Fprintf(buf, "type %s struct {\n", goName)
	writeFields(buf, schema)
	buf.WriteString("}\n\n")
}

func writeFields(buf *bytes.Buffer, schema jsonSchema) {
	props, _ := schema["properties"].(jsonSchema)
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fieldSchema, _ := props[k].(jsonSchema)
		fmt.Fprintf(buf, "%s %s `json:\"%s\"`\n", fieldName(k), schemaToGoType(fieldSchema), k)
	}
}
