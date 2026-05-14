package render

import (
	"strings"
	"testing"

	"github.com/cli-tools/jnav/internal/document"
)

func TestRowsShowFoldedEllipsis(t *testing.T) {
	root, err := document.ParseJSON([]byte(`{"documents":[{"id":1,"name":"alpha"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	rows := Rows(root, map[string]bool{"documents": true})
	var text []string
	for _, row := range rows {
		text = append(text, row.Label)
	}
	got := strings.Join(text, "\n")
	if !strings.Contains(got, "documents: [ ... ]") {
		t.Fatalf("rows did not contain folded array:\n%s", got)
	}
}

func TestRowsClipChildren(t *testing.T) {
	root := &document.Node{Kind: document.Array}
	for i := 0; i < MaxChildren+2; i++ {
		root.Array = append(root.Array, &document.Node{Kind: document.Number, Number: "1"})
	}
	rows := Rows(root, nil)
	if !strings.Contains(rows[len(rows)-2].Label, "... 2 more") {
		t.Fatalf("missing ellipsis row: %#v", rows[len(rows)-2])
	}
}
