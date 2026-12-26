package main

import (
	"reflect"
)

func walk(x any, fn func(input string)) {
	val := reflect.ValueOf(x)

	for _, field := range val.Fields() {
		switch field.Kind() {
		case reflect.String:
			fn(field.String())
		case reflect.Struct:
			walk(field.Interface(), fn)
		}
	}
}
