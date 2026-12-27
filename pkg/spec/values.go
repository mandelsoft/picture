package spec

import (
	"reflect"
	"strings"
)

// The fixed sets of values of fields are given by the struct tag values
// (values:"right,left,up,down"). A value of the set of exactly one field of
// a type implies the field: formats may write it without the key (box down
// is flow down).

// FieldValues returns the set of values of a field of a struct type given
// by its YAML key, nil if it has none.
func FieldValues(t reflect.Type, key string) []string {
	f, ok := yamlField(structOf(t), key)
	if !ok || f.Tag.Get("values") == "" {
		return nil
	}
	return strings.Split(f.Tag.Get("values"), ",")
}

// ImpliedFields returns the values implying a field of a struct type: the
// values of the sets of the fields that belong to exactly one field (value
// -> YAML key).
func ImpliedFields(t reflect.Type) map[string]string {
	t = structOf(t)
	res := map[string]string{}
	ambiguous := map[string]bool{}
	if t == nil {
		return res
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		vals := f.Tag.Get("values")
		if key == "" || key == "-" || vals == "" {
			continue
		}
		for _, v := range strings.Split(vals, ",") {
			if k, ok := res[v]; ok && k != key {
				ambiguous[v] = true
			}
			res[v] = key
		}
	}
	for v := range ambiguous {
		delete(res, v)
	}
	return res
}

// FieldType returns the declared type of the field of a struct type (or a
// pointer to it) given by its YAML key, nil if there is none.
func FieldType(t reflect.Type, key string) reflect.Type {
	f, ok := yamlField(structOf(t), key)
	if !ok {
		return nil
	}
	return f.Type
}

func yamlField(t reflect.Type, key string) (reflect.StructField, bool) {
	if t == nil {
		return reflect.StructField{}, false
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		k, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if k == key {
			return f, true
		}
	}
	return reflect.StructField{}, false
}

func structOf(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return nil
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	return t
}

// IsFlag reports whether a field of a struct type given by its YAML key is
// a flag: a boolean or a field marked by the struct tag flag:"true" (it
// takes true as value). Formats may write true flags without value.
func IsFlag(t reflect.Type, key string) bool {
	f, ok := yamlField(structOf(t), key)
	if !ok {
		return false
	}
	ft := f.Type
	for ft.Kind() == reflect.Pointer {
		ft = ft.Elem()
	}
	return ft.Kind() == reflect.Bool || f.Tag.Get("flag") == "true"
}
