package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cli-tools/jnav/internal/document"
)

const (
	MaxInlineString = 72
	MaxChildren     = 40
)

// Row is one visible rendered tree row.
type Row struct {
	Path       []string
	Depth      int
	Label      string
	Expandable bool
	Ellipsis   bool
}

// Rows renders a compact tree from root.
func Rows(root *document.Node, folded map[string]bool) []Row {
	var out []Row
	walk(&out, root, nil, "$", 0, folded)
	if len(out) == 0 {
		return []Row{{Label: "$ null"}}
	}
	return out
}

func walk(out *[]Row, node *document.Node, path []string, label string, depth int, folded map[string]bool) {
	if node == nil {
		*out = append(*out, Row{Path: clone(path), Depth: depth, Label: label + " null"})
		return
	}
	key := pathKey(path)
	expandable := node.Kind == document.Array || node.Kind == document.Object
	if !expandable {
		*out = append(*out, Row{Path: clone(path), Depth: depth, Label: label + " " + scalar(node)})
		return
	}
	if folded[key] {
		*out = append(*out, Row{Path: clone(path), Depth: depth, Label: label + " " + foldedValue(node), Expandable: true})
		return
	}

	switch node.Kind {
	case document.Array:
		*out = append(*out, Row{Path: clone(path), Depth: depth, Label: fmt.Sprintf("%s [", label), Expandable: true})
		limit := min(len(node.Array), MaxChildren)
		for i := 0; i < limit; i++ {
			childPath := append(clone(path), strconv.Itoa(i))
			walk(out, node.Array[i], childPath, fmt.Sprintf("[%d]", i), depth+1, folded)
		}
		if len(node.Array) > limit {
			*out = append(*out, Row{Depth: depth + 1, Label: fmt.Sprintf("... %d more", len(node.Array)-limit), Ellipsis: true})
		}
		*out = append(*out, Row{Depth: depth, Label: "]", Ellipsis: true})
	case document.Object:
		*out = append(*out, Row{Path: clone(path), Depth: depth, Label: fmt.Sprintf("%s {", label), Expandable: true})
		limit := min(len(node.Members), MaxChildren)
		for i := 0; i < limit; i++ {
			member := node.Members[i]
			childPath := append(clone(path), member.Key)
			walk(out, member.Value, childPath, quoteKey(member.Key)+":", depth+1, folded)
		}
		if len(node.Members) > limit {
			*out = append(*out, Row{Depth: depth + 1, Label: fmt.Sprintf("... %d more", len(node.Members)-limit), Ellipsis: true})
		}
		*out = append(*out, Row{Depth: depth, Label: "}", Ellipsis: true})
	}
}

func scalar(node *document.Node) string {
	switch node.Kind {
	case document.Null:
		return "null"
	case document.Bool:
		if node.Bool {
			return "true"
		}
		return "false"
	case document.Number:
		return node.Number.String()
	case document.String:
		q := strconv.Quote(node.String)
		if len(q) > MaxInlineString {
			return q[:MaxInlineString-4] + `..."`
		}
		return q
	default:
		return foldedValue(node)
	}
}

func foldedValue(node *document.Node) string {
	switch node.Kind {
	case document.Array:
		return "[ ... ]"
	case document.Object:
		return "{ ... }"
	default:
		return scalar(node)
	}
}

func quoteKey(key string) string {
	if isBareKey(key) {
		return key
	}
	return strconv.Quote(key)
}

func isBareKey(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		if i == 0 && !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_') {
			return false
		}
		if !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_') {
			return false
		}
	}
	return true
}

func pathKey(path []string) string {
	return strings.Join(path, "\x00")
}

func clone(path []string) []string {
	if len(path) == 0 {
		return nil
	}
	cp := make([]string, len(path))
	copy(cp, path)
	return cp
}
