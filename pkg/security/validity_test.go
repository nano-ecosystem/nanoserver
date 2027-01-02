package security

import "testing"

var testdata = []string{
	"123123kj123",
	"sdflsjsdfsdf",
	"SDdko300df",
}

var testdata2 = []string{
	"skdfd",
	" sdkfjf",
	"23409.sdf0#",
	"!sdlkfj,/ lksjf",
}

func TestValidateName(t *testing.T) {
	for _, name := range testdata {
		if !ValidateName(name) {
			t.Errorf("should pass name: %s", name)
			t.Fail()
		}
	}

	for _, name := range testdata2 {
		if ValidateName(name) {
			t.Errorf("should not pass name: %s", name)
			t.Fail()
		}
	}
}

// ValidatePhone owns the length checks previously tested through MaskPhone.
func TestValidatePhone(t *testing.T) {
	for input, want := range map[string]bool{
		"128888888888": false,
		"12888888888":  true,
		"15222544":     false,
	} {
		if got := ValidatePhone(input); got != want {
			t.Errorf("ValidatePhone(%q) = %t, want %t", input, got, want)
		}
	}
}
