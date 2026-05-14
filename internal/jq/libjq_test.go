package jq

import (
	"context"
	"strings"
	"testing"
)

func TestLibJQEvalIdentity(t *testing.T) {
	out, err := NewLibJQ().Eval(context.Background(), ".", []byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || string(out[0]) != `{"a":1}` {
		t.Fatalf("out = %q", out)
	}
}

func TestLibJQEvalMultipleOutputs(t *testing.T) {
	out, err := NewLibJQ().Eval(context.Background(), ".[]", []byte(`[1,2]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || string(out[0]) != "1" || string(out[1]) != "2" {
		t.Fatalf("out = %q", out)
	}
}

func TestLibJQCompileError(t *testing.T) {
	_, err := NewLibJQ().Eval(context.Background(), ".", []byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewLibJQ().Eval(context.Background(), ".[", []byte(`{"a":1}`))
	if err == nil || !strings.Contains(err.Error(), "compile") {
		t.Fatalf("err = %v", err)
	}
}
