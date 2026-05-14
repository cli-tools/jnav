package tui

import (
	"context"
	"testing"

	"github.com/cli-tools/jnav/internal/document"
)

type fakeEngine struct {
	results [][]byte
	err     error
}

func (f fakeEngine) Eval(context.Context, string, []byte) ([][]byte, error) {
	return f.results, f.err
}

func TestParseResultsWrapsMultipleOutputs(t *testing.T) {
	node, err := parseResults([][]byte{[]byte(`{"a":1}`), []byte(`{"b":2}`)})
	if err != nil {
		t.Fatal(err)
	}
	if node.Kind != document.Array || len(node.Array) != 2 {
		t.Fatalf("unexpected node: %#v", node)
	}
}

func TestModelScopesIntoSelectedNode(t *testing.T) {
	root, err := document.ParseJSON([]byte(`{"documents":[{"id":1}]}`))
	if err != nil {
		t.Fatal(err)
	}
	m := New(&document.Document{Path: "test.json", Root: root}, fakeEngine{})
	m.cursor = 1
	m.enterScope()
	if got := m.scopeLabel(); got != "$.documents" {
		t.Fatalf("scope = %s", got)
	}
	m.leaveScope()
	if got := m.scopeLabel(); got != "$" {
		t.Fatalf("scope after leave = %s", got)
	}
}

func TestModelScopesIntoFilteredResult(t *testing.T) {
	root, err := document.ParseJSON([]byte(`{"documents":[{"id":1}]}`))
	if err != nil {
		t.Fatal(err)
	}
	m := New(&document.Document{Path: "test.json", Root: root}, fakeEngine{
		results: [][]byte{[]byte(`[{"id":1}]`)},
	})
	m.input = ".documents"
	m.applyFilter()
	if m.filtered == nil {
		t.Fatal("expected filtered root")
	}
	m.cursor = 1
	m.enterScope()
	if got := m.scopeLabel(); got != "$[0]" {
		t.Fatalf("scope = %s", got)
	}
	m.leaveScope()
	if m.filtered == nil || m.filter != ".documents" {
		t.Fatalf("filter state was not restored")
	}
}
