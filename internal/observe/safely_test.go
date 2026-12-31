package observe

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSafely(t *testing.T) {
	var none []int
	err := Safely(func() error { return errors.New(string(rune(none[3]))) })
	if err == nil || !strings.Contains(err.Error(), "observe/safely_test.go:") {
		t.Fatalf("a fault became %v", err)
	}
	if err := Safely(func() error { panic("a secret") }); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("a fault became %v", err)
	}
	want := errors.New("as it is")
	if err := Safely(func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("an error became %v", err)
	}
}

// A job with a fault failed, and runs again.
func TestAJobWithAFault(t *testing.T) {
	o := New(time.Now, nil)
	var none map[string]int
	if err := o.Run(t.Context(), "job", func(context.Context) error { none["x"] = 1; return nil }); err == nil {
		t.Fatal("the fault is not an error")
	}
	jobs := o.Jobs()
	if len(jobs) != 1 || jobs[0].Running || jobs[0].Failures != 1 {
		t.Fatalf("%+v", jobs)
	}
	if err := o.Run(t.Context(), "job", func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
