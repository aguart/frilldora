//go:build js && wasm

// Command frilldora-wasm is the WebAssembly build of Frilldora for web
// pages. Build it with GOOS=js GOARCH=wasm (make wasm does) and load it
// with the wasm_exec.js of the same Go version. It sets globalThis.frilldora:
//
//	hide(visible, invisible, options?)  → Promise<string>
//	reveal(text, options?)              → Promise<string>
//	revealBytes(text, options?)         → Promise<Uint8Array>
//	clean(text)                         → Promise<string>
//
// The names follow frilldora.Hide: visible and text are strings; invisible
// is a string or a Uint8Array, and reveal returns it.
// options is {compress?: boolean, password?: string}; pass the same options
// to hide and reveal. A failed call rejects with an Error whose code is
// BAD_ARGUMENT, NO_PAYLOAD, INVALID_PAYLOAD, DECRYPT_FAILED,
// DECOMPRESS_FAILED, TOO_LARGE or ERROR.
//
// The work runs on the thread that calls it. With a password, Argon2id
// takes tens of milliseconds on a fast machine and more on a slow phone; a
// page that must never stutter can load the module in a Web Worker.
package main

import (
	"fmt"
	"syscall/js"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/internal/wasmapi"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("hide", export(hide))
	api.Set("reveal", export(func(args []js.Value) (any, error) { return reveal(args, false) }))
	api.Set("revealBytes", export(func(args []js.Value) (any, error) { return reveal(args, true) }))
	api.Set("clean", export(clean))
	js.Global().Set("frilldora", api)
	select {} // the functions above live only as long as the program
}

func hide(args []js.Value) (any, error) {
	visible, err := stringArg(args, 0, "visible")
	if err != nil {
		return nil, err
	}
	invisible, err := bytesArg(args, 1, "invisible")
	if err != nil {
		return nil, err
	}
	opts, err := optionsArg(args, 2)
	if err != nil {
		return nil, err
	}
	hidden, err := wasmapi.Hide([]byte(visible), invisible, opts)
	if err != nil {
		return nil, err
	}
	return string(hidden), nil
}

func reveal(args []js.Value, asBytes bool) (any, error) {
	text, err := stringArg(args, 0, "text")
	if err != nil {
		return nil, err
	}
	opts, err := optionsArg(args, 1)
	if err != nil {
		return nil, err
	}
	invisible, err := wasmapi.Reveal([]byte(text), opts)
	if err != nil {
		return nil, err
	}
	if !asBytes {
		return string(invisible), nil
	}
	array := js.Global().Get("Uint8Array").New(len(invisible))
	js.CopyBytesToJS(array, invisible)
	return array, nil
}

func clean(args []js.Value) (any, error) {
	text, err := stringArg(args, 0, "text")
	if err != nil {
		return nil, err
	}
	return frilldora.Clean(text), nil
}

// export turns fn into a JavaScript function that returns a Promise,
// resolved with the result of fn or rejected with an Error that carries a
// code. It also turns a panic into a rejection: an unrecovered panic would
// stop the Go program, and every later call would fail.
func export(fn func(args []js.Value) (any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) (promise any) {
		defer func() {
			if r := recover(); r != nil {
				promise = reject("ERROR", fmt.Sprint("internal error: ", r))
			}
		}()
		result, err := fn(args)
		if err != nil {
			return reject(wasmapi.Code(err), err.Error())
		}
		return js.Global().Get("Promise").Call("resolve", result)
	})
}

func reject(code, message string) js.Value {
	err := js.Global().Get("Error").New(message)
	err.Set("code", code)
	return js.Global().Get("Promise").Call("reject", err)
}

func badArgument(format string, a ...any) error {
	return fmt.Errorf("%w: %s", wasmapi.ErrBadArgument, fmt.Sprintf(format, a...))
}

func stringArg(args []js.Value, i int, name string) (string, error) {
	if i < len(args) && args[i].Type() == js.TypeString {
		return args[i].String(), nil
	}
	return "", badArgument("%s must be a string", name)
}

// bytesArg takes a string as its UTF-8 bytes, or the bytes of a Uint8Array.
func bytesArg(args []js.Value, i int, name string) ([]byte, error) {
	if i < len(args) {
		v := args[i]
		if v.Type() == js.TypeString {
			return []byte(v.String()), nil
		}
		if v.Type() == js.TypeObject && v.InstanceOf(js.Global().Get("Uint8Array")) {
			b := make([]byte, v.Length())
			js.CopyBytesToGo(b, v)
			return b, nil
		}
	}
	return nil, badArgument("%s must be a string or a Uint8Array", name)
}

// optionsArg reads {compress?: boolean, password?: string}; a missing,
// undefined or null options argument means no transforms.
func optionsArg(args []js.Value, i int) (wasmapi.Options, error) {
	var o wasmapi.Options
	if i >= len(args) || args[i].IsUndefined() || args[i].IsNull() {
		return o, nil
	}
	v := args[i]
	if v.Type() != js.TypeObject {
		return o, badArgument("options must be an object")
	}
	switch c := v.Get("compress"); c.Type() {
	case js.TypeUndefined, js.TypeNull:
	case js.TypeBoolean:
		o.Compress = c.Bool()
	default:
		return o, badArgument("options.compress must be a boolean")
	}
	switch p := v.Get("password"); p.Type() {
	case js.TypeUndefined, js.TypeNull:
	case js.TypeString:
		o.Encrypt, o.Password = true, p.String()
	default:
		return o, badArgument("options.password must be a string")
	}
	return o, nil
}
