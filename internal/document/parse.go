package document

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Document is a loaded JSON or JSONL file.
type Document struct {
	Path  string
	JSONL bool
	Root  *Node
}

// LoadFile reads one JSON or JSONL/NDJSON file.
func LoadFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	jsonl := isJSONL(path)
	var root *Node
	if jsonl {
		root, err = ParseJSONL(data)
	} else {
		root, err = ParseJSON(data)
	}
	if err != nil {
		return nil, err
	}
	return &Document{Path: path, JSONL: jsonl, Root: root}, nil
}

func isJSONL(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jsonl" || ext == ".ndjson"
}

// ParseJSON parses one JSON value preserving object key order.
func ParseJSON(data []byte) (*Node, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	node, err := parseValue(dec)
	if err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if tok, err := dec.Token(); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("parse json: %w", err)
		}
		return nil, fmt.Errorf("parse json: trailing token %v", tok)
	}
	return node, nil
}

// ParseJSONL parses non-blank lines as elements of a synthetic root array.
func ParseJSONL(data []byte) (*Node, error) {
	root := &Node{Kind: Array}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 32*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		node, err := ParseJSON(line)
		if err != nil {
			return nil, fmt.Errorf("parse jsonl line %d: %w", lineNo, err)
		}
		root.Array = append(root.Array, node)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read jsonl: %w", err)
	}
	return root, nil
}

func parseValue(dec *json.Decoder) (*Node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			node := &Node{Kind: Object}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("object key is %T", keyTok)
				}
				child, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				node.Members = append(node.Members, Member{Key: key, Value: child})
			}
			if end, err := dec.Token(); err != nil || end != json.Delim('}') {
				if err != nil {
					return nil, err
				}
				return nil, fmt.Errorf("expected object end")
			}
			return node, nil
		case '[':
			node := &Node{Kind: Array}
			for dec.More() {
				child, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				node.Array = append(node.Array, child)
			}
			if end, err := dec.Token(); err != nil || end != json.Delim(']') {
				if err != nil {
					return nil, err
				}
				return nil, fmt.Errorf("expected array end")
			}
			return node, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %q", v)
		}
	case nil:
		return &Node{Kind: Null}, nil
	case bool:
		return &Node{Kind: Bool, Bool: v}, nil
	case json.Number:
		return &Node{Kind: Number, Number: v}, nil
	case string:
		return &Node{Kind: String, String: v}, nil
	default:
		return nil, fmt.Errorf("unexpected token %T", tok)
	}
}
