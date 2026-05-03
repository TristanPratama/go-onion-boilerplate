package helper

import (
	"reflect"

	"github.com/microcosm-cc/bluemonday"
)

func SanitizeString(text string) string {
	p := bluemonday.UGCPolicy()

	return p.Sanitize(text)
}

func RecursiveSanitize(v reflect.Value) {
	if !v.CanSet() {
		return
	}

	switch v.Kind() {
	case reflect.String:
		v.SetString(SanitizeString(v.String()))
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			RecursiveSanitize(v.Field(i))
		}
	case reflect.Ptr:
		if !v.IsNil() {
			RecursiveSanitize(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			RecursiveSanitize(v.Index(i))
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			val := v.MapIndex(key)
			if val.Kind() == reflect.String {
				newVal := reflect.ValueOf(SanitizeString(val.String()))
				v.SetMapIndex(key, newVal)
			} else if val.Kind() == reflect.Ptr || val.Kind() == reflect.Struct {
				RecursiveSanitize(val)
			}
		}
	}
}
