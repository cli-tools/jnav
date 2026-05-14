package document

import (
	"strings"
	"testing"
)

func TestParseJSONPreservesObjectOrder(t *testing.T) {
	root, err := ParseJSON([]byte(`{"z":1,"a":{"b":2},"list":[true,null]}`))
	if err != nil {
		t.Fatal(err)
	}
	if root.Kind != Object || len(root.Members) != 3 {
		t.Fatalf("unexpected root: %#v", root)
	}
	if got := root.Members[0].Key; got != "z" {
		t.Fatalf("first key = %q", got)
	}
	data, err := root.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != `{"z":1,"a":{"b":2},"list":[true,null]}` {
		t.Fatalf("json = %s", got)
	}
}

func TestParseJSONLAsArray(t *testing.T) {
	root, err := ParseJSONL([]byte("{\"a\":1}\n\n{\"b\":2}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if root.Kind != Array || len(root.Array) != 2 {
		t.Fatalf("unexpected root: %#v", root)
	}
}

func TestParseJSONLReportsLine(t *testing.T) {
	_, err := ParseJSONL([]byte("{\"a\":1}\nnope\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v", err)
	}
}
