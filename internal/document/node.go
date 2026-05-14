package document

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// Kind is the JSON node kind.
type Kind int

const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

// Member stores an object key/value pair in source order.
type Member struct {
	Key   string
	Value *Node
}

// Node is an ordered JSON value.
type Node struct {
	Kind    Kind
	Bool    bool
	Number  json.Number
	String  string
	Array   []*Node
	Members []Member
}

// Child returns the direct child identified by a path segment.
func (n *Node) Child(seg string) (*Node, bool) {
	if n == nil {
		return nil, false
	}
	switch n.Kind {
	case Object:
		for i := range n.Members {
			if n.Members[i].Key == seg {
				return n.Members[i].Value, true
			}
		}
	case Array:
		idx, err := strconv.Atoi(seg)
		if err == nil && idx >= 0 && idx < len(n.Array) {
			return n.Array[idx], true
		}
	}
	return nil, false
}

// At returns the node at path from this node.
func (n *Node) At(path []string) (*Node, bool) {
	cur := n
	for _, seg := range path {
		next, ok := cur.Child(seg)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

// JSON returns compact JSON for this node.
func (n *Node) JSON() ([]byte, error) {
	var buf bytes.Buffer
	if err := n.WriteJSON(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteJSON writes compact JSON while preserving object order.
func (n *Node) WriteJSON(buf *bytes.Buffer) error {
	if n == nil {
		buf.WriteString("null")
		return nil
	}
	switch n.Kind {
	case Null:
		buf.WriteString("null")
	case Bool:
		if n.Bool {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case Number:
		buf.WriteString(n.Number.String())
	case String:
		b, _ := json.Marshal(n.String)
		buf.Write(b)
	case Array:
		buf.WriteByte('[')
		for i, child := range n.Array {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := child.WriteJSON(buf); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case Object:
		buf.WriteByte('{')
		for i, member := range n.Members {
			if i > 0 {
				buf.WriteByte(',')
			}
			key, _ := json.Marshal(member.Key)
			buf.Write(key)
			buf.WriteByte(':')
			if err := member.Value.WriteJSON(buf); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("unknown node kind %d", n.Kind)
	}
	return nil
}
