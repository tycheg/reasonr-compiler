package vm

import (
	"fmt"
	"sort"
	"sync"

	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/runtime/bytecode"
)

// NativeFunc is the Go body of a native function (plan 0030): pure and
// deterministic; it takes the arguments in the declared order and writes
// its result into the arena.
type NativeFunc func(a *model.Arena, args []model.Value) (model.Value, error)

var natives sync.Map // "Module.func" → NativeFunc

// RegisterNative links the body of native function name ("Geo.cell"); a
// package of a native module calls it in init.
func RegisterNative(name string, fn NativeFunc) { natives.Store(name, fn) }

// Natives lists the linked native functions.
func Natives() []string {
	var out []string
	natives.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	sort.Strings(out)
	return out
}

// ErrNoNative: the model declares a native function that is not linked.
var ErrNoNative = fmt.Errorf("the native function is not linked")

// native calls a native function by the site's name.
func (r *run) native(s *bytecode.Site, regs []model.Value) (model.Value, error) {
	fn, ok := natives.Load(s.Name)
	if !ok {
		return model.None, fmt.Errorf("%w: %s", ErrNoNative, s.Name)
	}
	args := make([]model.Value, len(s.Args))
	for i, a := range s.Args {
		args[i] = regs[a]
	}
	return fn.(NativeFunc)(r.a, args)
}

// CallNative calls a linked native function by name.
func CallNative(name string, a *model.Arena, args []model.Value) (model.Value, error) {
	fn, ok := natives.Load(name)
	if !ok {
		return model.None, fmt.Errorf("%w: %s", ErrNoNative, name)
	}
	return fn.(NativeFunc)(a, args)
}
