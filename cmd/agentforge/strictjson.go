package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reject case aliases, duplicate keys, excessive nesting, unknown keys,
// invalid UTF-8 and trailing data. Struct JSON names must match exactly.
func decodeStrict(b []byte, dst any) error {
	if !utf8.Valid(b) {
		return errors.New("invalid UTF-8")
	}
	typ := reflect.TypeOf(dst)
	if typ == nil || typ.Kind() != reflect.Pointer {
		return errors.New("JSON destination must be a pointer")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var walk func(int, reflect.Type) error
	walk = func(depth int, typ reflect.Type) error {
		if depth > 64 {
			return errors.New("JSON nesting exceeds limit")
		}
		for typ != nil && typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		t, err := d.Token()
		if err != nil {
			return err
		}
		switch t {
		case json.Delim('{'):
			seen := map[string]bool{}
			fields := map[string]reflect.Type{}
			if typ != nil && typ.Kind() == reflect.Struct {
				for i := 0; i < typ.NumField(); i++ {
					f := typ.Field(i)
					name := strings.Split(f.Tag.Get("json"), ",")[0]
					if name == "" {
						name = f.Name
					}
					if name != "-" {
						fields[name] = f.Type
					}
				}
			}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return err
				}
				s, ok := key.(string)
				if !ok {
					return errors.New("expected object key")
				}
				k := strings.Map(func(r rune) rune {
					min := r
					for q := unicode.SimpleFold(r); q != r; q = unicode.SimpleFold(q) {
						if q < min {
							min = q
						}
					}
					return min
				}, s)
				if seen[k] {
					return fmt.Errorf("duplicate JSON key %q", s)
				}
				seen[k] = true
				var child reflect.Type
				if typ != nil && typ.Kind() == reflect.Struct {
					child = fields[s]
					if child == nil {
						return fmt.Errorf("unknown or incorrectly cased JSON key %q", s)
					}
				} else if typ != nil && typ.Kind() == reflect.Map {
					child = typ.Elem()
				}
				if err = walk(depth+1, child); err != nil {
					return err
				}
			}
			_, err = d.Token()
			return err
		case json.Delim('['):
			var child reflect.Type
			if typ != nil && (typ.Kind() == reflect.Array || typ.Kind() == reflect.Slice) {
				child = typ.Elem()
			}
			for d.More() {
				if err = walk(depth+1, child); err != nil {
					return err
				}
			}
			_, err = d.Token()
			return err
		case json.Delim('}'), json.Delim(']'):
			return errors.New("unexpected closing delimiter")
		default:
			return nil
		}
	}
	if err := walk(0, typ.Elem()); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("trailing JSON data")
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
