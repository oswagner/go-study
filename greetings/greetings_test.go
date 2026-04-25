package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "Wagner"
	want := regexp.MustCompile(`\b` + name + `\b`)
	msg, err := Hello("Wagner")

	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hello("Wagner") = %q, %v, want match for %#q, nil`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", error`, msg, err)
	}
}
