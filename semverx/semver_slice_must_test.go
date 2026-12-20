package semverx_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/magic-lib/go-plat-utils/semverx"
)

func TestSlice(t *testing.T) {
	cases := []struct {
		in   string
		want []uint64
	}{
		{"1.2.3", []uint64{1, 2, 3}},
		{"v1.2.3-beta.1+build.5", []uint64{1, 2, 3}},
		{"v1.2", []uint64{1, 2, 0}},
		{"7", []uint64{7, 0, 0}},
		{"0.0.0", []uint64{0, 0, 0}},
	}
	for _, c := range cases {
		got, err := semverx.Slice(c.in)
		if err != nil {
			t.Fatalf("Slice(%q) unexpected error: %v", c.in, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("Slice(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	for _, in := range []string{"", "abc", "1.2.x"} {
		if got, err := semverx.Slice(in); err == nil {
			t.Fatalf("Slice(%q) = %v, want error", in, got)
		}
	}
}

func TestMust(t *testing.T) {
	if got := semverx.Must("v1.2").String(); got != "1.2.0" {
		t.Fatalf("Must(v1.2) = %s, want 1.2.0", got)
	}
	if got := semverx.Must("1.2.3-rc.1+meta").String(); got != "1.2.3-rc.1+meta" {
		t.Fatalf("Must = %s", got)
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Must(abc) should panic")
		}
		err, ok := r.(error)
		if !ok || !strings.Contains(err.Error(), "abc") {
			t.Fatalf("panic value = %#v, want error containing input", r)
		}
	}()
	semverx.Must("abc")
}
