package settings

import "testing"

func TestRegistrationSelections(t *testing.T) {
	available := []RegistrationMethod{{ID: "first"}, {ID: "second"}}
	for _, methods := range [][]string{{}, {"first"}, {"second"}, {"second", "first"}} {
		if err := validateRegistrationMethods(methods, available); err != nil {
			t.Errorf("selection %v: %v", methods, err)
		}
	}
	for _, methods := range [][]string{nil, {"other"}, {"first", "first"}} {
		if validateRegistrationMethods(methods, available) == nil {
			t.Errorf("unexpectedly accepted %v", methods)
		}
	}
}
