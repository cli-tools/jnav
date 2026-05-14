package jq

/*
#cgo LDFLAGS: -ljq -lonig -lm
#include <stdlib.h>
#include <string.h>
#include <jq.h>
#include <jv.h>

static char* jnav_dump(jv value) {
	jv dumped = jv_dump_string(value, 0);
	const char* text = jv_string_value(dumped);
	char* out = strdup(text == NULL ? "" : text);
	jv_free(dumped);
	return out;
}

static char* jnav_invalid_message(jv value) {
	if (!jv_invalid_has_msg(jv_copy(value))) {
		jv_free(value);
		return strdup("invalid jq result");
	}
	jv msg = jv_invalid_get_msg(value);
	jv dumped = jv_dump_string(msg, 0);
	const char* text = jv_string_value(dumped);
	char* out = strdup(text == NULL ? "invalid jq result" : text);
	jv_free(dumped);
	return out;
}
*/
import "C"

import (
	"context"
	"fmt"
	"strings"
	"unsafe"
)

// LibJQ evaluates jq expressions using libjq.
type LibJQ struct{}

// NewLibJQ creates a libjq engine.
func NewLibJQ() *LibJQ {
	return &LibJQ{}
}

// Eval evaluates expr against input and returns compact JSON outputs.
func (l *LibJQ) Eval(ctx context.Context, expr string, input []byte) ([][]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if strings.TrimSpace(expr) == "" {
		expr = "."
	}

	state := C.jq_init()
	if state == nil {
		return nil, fmt.Errorf("jq init failed")
	}
	defer C.jq_teardown(&state)

	cExpr := C.CString(expr)
	defer C.free(unsafe.Pointer(cExpr))
	if C.jq_compile(state, cExpr) == 0 {
		return nil, fmt.Errorf("jq compile failed: %s", expr)
	}

	if len(input) == 0 {
		nullInput := C.CString("null")
		defer C.free(unsafe.Pointer(nullInput))
		inputValue := C.jv_parse(nullInput)
		if C.jv_get_kind(inputValue) == C.JV_KIND_INVALID {
			msg := C.jnav_invalid_message(inputValue)
			defer C.free(unsafe.Pointer(msg))
			return nil, fmt.Errorf("jq input parse failed: %s", C.GoString(msg))
		}
		C.jq_start(state, inputValue, 0)
	} else {
		inputValue := C.jv_parse_sized((*C.char)(unsafe.Pointer(&input[0])), C.int(len(input)))
		if C.jv_get_kind(inputValue) == C.JV_KIND_INVALID {
			msg := C.jnav_invalid_message(inputValue)
			defer C.free(unsafe.Pointer(msg))
			return nil, fmt.Errorf("jq input parse failed: %s", C.GoString(msg))
		}
		C.jq_start(state, inputValue, 0)
	}
	var out [][]byte
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		value := C.jq_next(state)
		if C.jv_get_kind(value) == C.JV_KIND_INVALID {
			if C.jv_invalid_has_msg(C.jv_copy(value)) != 0 {
				msg := C.jnav_invalid_message(value)
				defer C.free(unsafe.Pointer(msg))
				return nil, fmt.Errorf("jq runtime error: %s", C.GoString(msg))
			}
			C.jv_free(value)
			break
		}
		dumped := C.jnav_dump(value)
		out = append(out, []byte(C.GoString(dumped)))
		C.free(unsafe.Pointer(dumped))
	}
	return out, nil
}
