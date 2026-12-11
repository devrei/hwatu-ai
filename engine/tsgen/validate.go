package tsgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
)

// Validate checks that JSON really has the shape Generate declares for t:
// every required key there, no key the type does not know, no null where
// the type does not allow one, and enum values among their constants. The
// generated types are only as true as this check: encoding/json writes a nil
// slice as null, which the types say never happens.
//
// A field with a `ts` tag is checked only for its JSON kind (a Seat is a
// number); the tag's narrower meaning is the field's own promise.
func Validate(c Config, t reflect.Type, data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return err
	}
	return validator{c}.check(t, v, "$")
}

type validator struct{ c Config }

func (c validator) check(t reflect.Type, v any, at string) error {
	if t == rawMessage {
		return nil
	}
	if v == nil {
		return fmt.Errorf("%s: null, where the type is %v", at, t)
	}
	for _, e := range c.c.Enums {
		if e.Type == t {
			s, ok := v.(string)
			if !ok || !slices.Contains(e.Values, s) {
				return fmt.Errorf("%s: %v is not a %s (%q)", at, v, e.Name, e.Values)
			}
			return nil
		}
	}
	switch t.Kind() {
	case reflect.String:
		return want[string](v, at, "a string")
	case reflect.Bool:
		return want[bool](v, at, "true or false")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return want[json.Number](v, at, "a number")
	case reflect.Pointer:
		return c.check(t.Elem(), v, at)
	case reflect.Slice, reflect.Array:
		items, ok := v.([]any)
		if !ok {
			return fmt.Errorf("%s: %v, where the type is a list", at, v)
		}
		if t.Kind() == reflect.Array && len(items) != t.Len() {
			return fmt.Errorf("%s: %d items, where the type holds exactly %d", at, len(items), t.Len())
		}
		for i, item := range items {
			if err := c.check(t.Elem(), item, at+"["+strconv.Itoa(i)+"]"); err != nil {
				return err
			}
		}
		return nil
	case reflect.Map:
		obj, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: %v, where the type is an object", at, v)
		}
		for k, item := range obj {
			if err := c.check(t.Elem(), item, at+"."+k); err != nil {
				return err
			}
		}
		return nil
	case reflect.Struct:
		return c.object(t, v, at)
	}
	return fmt.Errorf("%s: %v has no rule", at, t)
}

func (c validator) object(t reflect.Type, v any, at string) error {
	obj, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: %v, where the type is %v", at, v, t)
	}
	fs, err := fields(t)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, f := range fs {
		known[f.key] = true
		item, present := obj[f.key]
		if !present {
			if f.optional {
				continue
			}
			return fmt.Errorf("%s: no %q, which %s requires", at, f.key, f.path)
		}
		if item == nil && f.typ.Kind() == reflect.Pointer && !f.optional {
			continue // the type says T | null
		}
		if err := c.check(f.typ, item, at+"."+f.key); err != nil {
			return err
		}
	}
	for k := range obj {
		if !known[k] {
			return fmt.Errorf("%s: %q is not a key of %v", at, k, t)
		}
	}
	return nil
}

func want[T any](v any, at, what string) error {
	if _, ok := v.(T); !ok {
		return fmt.Errorf("%s: %v, where the type is %s", at, v, what)
	}
	return nil
}
