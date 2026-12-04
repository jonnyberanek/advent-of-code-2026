package test

import (
	"reflect"
	"testing"
)

func AssertEquals[D comparable](t *testing.T, expected D, actual D) {
	if expected != actual {
		t.Errorf("Actual value does not match expected value.\nExpected: %v\nActual:   %v", expected, actual)
	}
}


func AssertDeepEquals[D any](t *testing.T, expected D, actual D) {
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("Actual value does not match expected value.\nExpected: %v\nActual:   %v", expected, actual)
	}
}
