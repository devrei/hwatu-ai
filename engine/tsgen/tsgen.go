// Package tsgen writes TypeScript types for Go values that are sent as JSON,
// and checks real JSON against the same types. The Go structs stay the one
// source of truth: the web never declares a shape by hand that Go might stop
// sending.
//
// The rules follow encoding/json: a field's key is its json tag name (or the
// field name), omitempty makes it optional, an embedded struct's fields are
// flattened into its parent, [2]T becomes a tuple, and json.RawMessage can
// hold anything. Two kinds of type need more than reflection can see:
//
//   - a named string type with constants (game.Action) becomes a union of
//     its values, read from the package's source by ConstValues;
//   - a field whose Go type is wider than its values (a seat is an int, but
//     only 0 or 1) names its TypeScript type in a tag: `ts:"Seat"`.
//
// Generics, interfaces, channels and custom MarshalJSON methods have no rule
// here: Generate refuses them rather than guess.
package tsgen

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Named is a struct type the web refers to by name.
type Named struct {
	Type reflect.Type
	Name string // its TypeScript name
	Doc  string // one line, written above it
}

// Enum is a named string type whose values are its constants.
type Enum struct {
	Type   reflect.Type
	Name   string
	Values []string
	Doc    string
}

// Config is everything one generated file holds.
type Config struct {
	Header  string // written first: a comment, and aliases the `ts` tags use
	Enums   []Enum
	Structs []Named
}

// Of is reflect.Type for T, without needing a value: Of[game.Move]().
func Of[T any]() reflect.Type { return reflect.TypeFor[T]() }

var (
	rawMessage = Of[json.RawMessage]()
	marshaler  = Of[json.Marshaler]()
)

// Generate writes the TypeScript file. It fails on any struct that refers to
// a struct or string type the config does not name, so nothing is skipped.
func Generate(c Config) (string, error) {
	g := gen{c: c}
	var b strings.Builder
	b.WriteString(c.Header)
	for _, e := range c.Enums {
		if e.Type.Kind() != reflect.String {
			return "", fmt.Errorf("%v: an enum must be a string type", e.Type)
		}
		if len(e.Values) == 0 {
			return "", fmt.Errorf("%v has no values", e.Type)
		}
		quoted := make([]string, len(e.Values))
		for i, v := range e.Values {
			quoted[i] = strconv.Quote(v)
		}
		fmt.Fprintf(&b, "\n/** %s */\nexport type %s = %s;\n", e.Doc, e.Name, strings.Join(quoted, " | "))
	}
	for _, n := range c.Structs {
		if n.Type.Kind() != reflect.Struct {
			return "", fmt.Errorf("%v is not a struct", n.Type)
		}
		body, err := g.object(n.Type, "")
		if err != nil {
			return "", fmt.Errorf("%s: %w", n.Name, err)
		}
		fmt.Fprintf(&b, "\n/** %s */\nexport type %s = %s;\n", n.Doc, n.Name, body)
	}
	return b.String(), nil
}

type gen struct{ c Config }

// field is one JSON key of a struct, after flattening embedded structs.
type field struct {
	key      string
	typ      reflect.Type
	optional bool
	ts       string // the `ts` tag, if any
	path     string // Go path, for errors: "Decision.Why"
}

// fields lists a struct's JSON keys in order, as encoding/json would write them.
func fields(t reflect.Type) ([]field, error) {
	var out []field
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		// An embedded struct's fields join its parent's, even when the
		// embedded type itself is unexported, as in encoding/json.
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			inner, err := fields(f.Type)
			if err != nil {
				return nil, err
			}
			out = append(out, inner...)
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out = append(out, field{key: name, typ: f.Type, optional: slices.Contains(strings.Split(opts, ","), "omitempty"),
			ts: f.Tag.Get("ts"), path: t.Name() + "." + f.Name})
	}
	return out, nil
}

func (g gen) object(t reflect.Type, indent string) (string, error) {
	fs, err := fields(t)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("{\n")
	for _, f := range fs {
		typ := f.ts
		if typ == "" {
			if typ, err = g.typeText(f.typ, indent+"  "); err != nil {
				return "", fmt.Errorf("%s: %w", f.path, err)
			}
		}
		opt := ""
		if f.optional {
			opt = "?"
		}
		if f.typ.Kind() == reflect.Pointer && !f.optional {
			typ += " | null" // a nil pointer without omitempty is written as null
		}
		fmt.Fprintf(&b, "%s  %s%s: %s;\n", indent, key(f.key), opt, typ)
	}
	b.WriteString(indent + "}")
	return b.String(), nil
}

// key quotes a JSON key that is not a plain identifier.
func key(k string) string {
	for i, r := range k {
		if !(r == '_' || r == '$' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			return strconv.Quote(k)
		}
	}
	return k
}

func (g gen) name(t reflect.Type) (string, bool) {
	for _, e := range g.c.Enums {
		if e.Type == t {
			return e.Name, true
		}
	}
	for _, n := range g.c.Structs {
		if n.Type == t {
			return n.Name, true
		}
	}
	return "", false
}

func (g gen) typeText(t reflect.Type, indent string) (string, error) {
	if t == rawMessage {
		return "unknown", nil
	}
	if t.Implements(marshaler) || reflect.PointerTo(t).Implements(marshaler) {
		return "", fmt.Errorf("%v has its own MarshalJSON: no rule for it", t)
	}
	if n, ok := g.name(t); ok {
		return n, nil
	}
	switch t.Kind() {
	case reflect.String:
		if t.Name() != "string" {
			return "", fmt.Errorf("%v is a named string type: list it as an enum, or give the field a ts tag", t)
		}
		return "string", nil
	case reflect.Bool:
		return "boolean", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "number", nil
	case reflect.Pointer:
		return g.typeText(t.Elem(), indent)
	case reflect.Slice:
		elem, err := g.typeText(t.Elem(), indent)
		if err != nil {
			return "", err
		}
		if strings.ContainsAny(elem, " |") {
			elem = "(" + elem + ")"
		}
		return elem + "[]", nil
	case reflect.Array:
		elem, err := g.typeText(t.Elem(), indent)
		if err != nil {
			return "", err
		}
		return "[" + strings.Repeat(elem+", ", t.Len()-1) + elem + "]", nil
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return "", fmt.Errorf("%v: only maps with string keys become objects", t)
		}
		elem, err := g.typeText(t.Elem(), indent)
		if err != nil {
			return "", err
		}
		return "Record<string, " + elem + ">", nil
	case reflect.Struct:
		if t.Name() != "" {
			return "", fmt.Errorf("struct %v is not in the config: name it there", t)
		}
		return g.object(t, indent)
	}
	return "", fmt.Errorf("%v (%s) has no TypeScript rule", t, t.Kind())
}

// ConstValues reads the values of a string type's constants from the Go
// files in dir (tests left out), in the order they are declared:
// ConstValues("game", "Action") gives play, take, go, stop.
func ConstValues(dir, typeName string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	var out []string
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != typeName {
					continue
				}
				for _, v := range vs.Values {
					lit, ok := v.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						return nil, fmt.Errorf("%s: a %s constant is not a string literal", fset.Position(v.Pos()), typeName)
					}
					s, _ := strconv.Unquote(lit.Value)
					out = append(out, s)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no %s constants in %s", typeName, dir)
	}
	return out, nil
}
