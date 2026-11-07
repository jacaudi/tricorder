package a

import (
	"bytes"
	"encoding/json"
	"testing"

	jsonalias "encoding/json"

	fakejson "a/jsonlike"
)

var shared []byte

func TestMarshalBoth(t *testing.T) {
	gotJSON, err := json.Marshal(point{})
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(point{X: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotJSON, wantJSON) { // want `compares JSON bytes; compare the decoded values \(Go test comments: compare stable results\)`
		t.Error("differ")
	}
}

// MarshalIndent counts, so does an assignment and an import alias.
func TestMarshalIndentAssigned(t *testing.T) {
	var got, want []byte
	var err error
	got, err = json.MarshalIndent(point{}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	want, err = jsonalias.Marshal(point{})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, want) { // want `compares JSON bytes`
		t.Error("same")
	}
}

// One side not from Marshal.
func TestOneSideLiteral(t *testing.T) {
	got, err := json.Marshal(point{})
	if err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"X":0}`)
	if !bytes.Equal(got, want) {
		t.Error("differ")
	}
	if !bytes.Equal(got, []byte(`{}`)) {
		t.Error("differ")
	}
}

// A Marshal of another package with the same name and another path.
func TestOtherPackage(t *testing.T) {
	got, _ := json.Marshal(point{})
	fake, _ := fakejson.Marshal(point{})
	other, _ := fakejson.Marshal(point{})
	if !bytes.Equal(got, fake) {
		t.Error("differ")
	}
	if !bytes.Equal(fake, other) {
		t.Error("differ")
	}
}

// A parameter and a variable of another function are not assigned here.
func compare(t *testing.T, got []byte) {
	want, _ := json.Marshal(point{})
	if !bytes.Equal(got, want) {
		t.Error("differ")
	}
	shared, _ = json.Marshal(point{})
	if !bytes.Equal(shared, want) {
		t.Error("differ")
	}
}

// Other bytes functions and other uses of Marshal are not reported.
func TestOthers(t *testing.T) {
	got, _ := json.Marshal(point{})
	want, _ := json.Marshal(point{})
	if bytes.Compare(got, want) != 0 || string(got) != string(want) {
		t.Error("differ")
	}
	if !bytes.HasPrefix(got, want) {
		t.Error("differ")
	}
}

func twoValues() ([]byte, error) { return nil, nil }

// A variable counts only when every assignment of it is a Marshal result.
func TestReassigned(t *testing.T) {
	got, _ := json.Marshal(point{})
	want, _ := json.Marshal(point{X: 1})
	got = []byte("x")
	if !bytes.Equal(got, want) {
		t.Error("differ")
	}
}

func TestReassignedMultiValue(t *testing.T) {
	var err error
	got, err := json.Marshal(point{})
	want, err := json.Marshal(point{X: 1})
	if err != nil {
		t.Fatal(err)
	}
	want, err = twoValues()
	if !bytes.Equal(got, want) {
		t.Error("differ")
	}
}

// A var declaration with values assigns like := does.
func TestVarDeclaration(t *testing.T) {
	var got, err = json.Marshal(point{})
	if err != nil {
		t.Fatal(err)
	}
	var want, _ = json.MarshalIndent(point{}, "", " ")
	if !bytes.Equal(got, want) { // want `compares JSON bytes`
		t.Error("differ")
	}
}

func TestVarDeclarationOtherValue(t *testing.T) {
	var got, _ = json.Marshal(point{})
	var want = []byte("x")
	if !bytes.Equal(got, want) {
		t.Error("differ")
	}
}
