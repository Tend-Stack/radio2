//go:build js && wasm

// Command validate-wasm exposes the reference validator to the browser as
// radio2Validate(json) -> {ok, errors:[{pointer,message}], warnings:[...]}.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/Tend-Stack/radio2/site/internal/wasm"
)

func main() {
	js.Global().Set("radio2Validate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return "{\"ok\":false,\"errors\":[{\"pointer\":\"\",\"message\":\"no document\"}],\"warnings\":[]}"
		}
		out, _ := json.Marshal(wasm.Validate(args[0].String()))
		return string(out) // a JSON string; the page parses it
	}))
	js.Global().Set("radio2Ready", true)
	select {}
}
