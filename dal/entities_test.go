package dal

import (
	"reflect"
	"testing"
)

func TestJsonFieldScanObject(t *testing.T) {
	var j JsonField
	if err := j.Scan(`{"k": "v"}`); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	want := JsonField{"k": "v"}
	if !reflect.DeepEqual(j, want) {
		t.Errorf("Scan = %#v, want %#v", j, want)
	}
}

func TestJsonFieldScanInvalid(t *testing.T) {
	var j JsonField
	if err := j.Scan("<html>"); err == nil {
		t.Fatal("Scan(<html>) returned no error")
	}
}

func TestJsonFieldScanNonObject(t *testing.T) {
	for _, in := range []string{"[1]", `"s"`, "1"} {
		var j JsonField
		if err := j.Scan(in); err == nil {
			t.Errorf("Scan(%s) returned no error", in)
		}
		if j != nil {
			t.Errorf("Scan(%s) set the field to %#v, want it untouched", in, j)
		}
	}
}
