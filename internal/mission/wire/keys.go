// Package wire checks exact JSON object shapes before decoding.
package wire

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"unicode/utf8"
)

// Validate rejects ambiguous JSON. Unmarshal folds field names and discards duplicate keys. Check the token
// stream against the wire tags before that information is lost.
func Validate[T any](data []byte) error {
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := validateValue(dec, reflect.TypeFor[T]()); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

func validateValue(dec *json.Decoder, typ reflect.Type) error {
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("read case value: %w", err)
	}
	switch typ.Kind() {
	case reflect.Struct:
		if tok != json.Delim('{') {
			return errors.New("expected object")
		}
		if err := validateObject(dec, typ); err != nil {
			return err
		}
	case reflect.Slice:
		if tok != json.Delim('[') {
			return errors.New("expected array")
		}
		for dec.More() {
			if err := validateValue(dec, typ.Elem()); err != nil {
				return err
			}
		}
	case reflect.String:
		if _, ok := tok.(string); !ok {
			return errors.New("expected string")
		}
		return nil
	case reflect.Int:
		if _, ok := tok.(json.Number); !ok {
			return errors.New("expected number")
		}
		return nil
	default:
		return fmt.Errorf("unsupported case field type %s", typ)
	}
	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("close case value: %w", err)
	}
	return nil
}

func validateObject(dec *json.Decoder, typ reflect.Type) error {
	remaining := make(map[string]reflect.Type, typ.NumField())
	for i := range typ.NumField() {
		field := typ.Field(i)
		remaining[field.Tag.Get("json")] = field.Type
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return fmt.Errorf("read field name: %w", err)
		}
		name, ok := key.(string)
		field, exists := remaining[name]
		if !ok || !exists {
			return errors.New("unknown or duplicate field")
		}
		delete(remaining, name)
		if err := validateValue(dec, field); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if len(remaining) > 0 {
		return fmt.Errorf("missing required field in %s", typ)
	}
	return nil
}
