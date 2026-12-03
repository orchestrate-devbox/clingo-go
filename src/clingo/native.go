//go:build clingo && cgo

package clingo

/*
#cgo LDFLAGS: -lclingo
#include <stdlib.h>
#include <clingo.h>

// These helpers only construct C arguments. All solving is performed by libclingo.
static bool new_control(char **args, size_t count, clingo_control_t **ctl) {
    return clingo_control_new((char const * const *)args, count, NULL, NULL, 20, ctl);
}
static bool ground_base(clingo_control_t *ctl) {
    clingo_part_t const part = {"base", NULL, 0};
    return clingo_control_ground(ctl, &part, 1, NULL, NULL);
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strconv"
	"unsafe"
)

// Clingo's error information is thread-local. Keep all calls and error
// retrieval for a control on the same OS thread.
func solveNative(ctx context.Context, req Request) (result Result, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ctl, e := createControl(req)
	if e != nil {
		return Result{}, e
	}
	defer C.clingo_control_free(ctl)

	base := C.CString("base")
	defer C.free(unsafe.Pointer(base))
	program := C.CString(req.Program)
	defer C.free(unsafe.Pointer(program))
	if !bool(C.clingo_control_add(ctl, base, nil, 0, program)) {
		return Result{}, nativeError("add program")
	}
	if e := ctx.Err(); e != nil {
		return Result{}, e
	}
	if !bool(C.ground_base(ctl)) {
		return Result{}, nativeError("ground base")
	}
	if e := ctx.Err(); e != nil {
		return Result{}, e
	}

	return runNativeSolve(ctx, ctl, req, nil)
}

func createControl(req Request) (*C.clingo_control_t, error) {
	options := []string{"--models=" + strconv.Itoa(req.MaxModels)}
	if req.StatisticsLevel > 0 {
		options = append(options, "--stats="+strconv.Itoa(req.StatisticsLevel))
	}
	options = append(options, req.Options...)
	// The argument vector and strings are all C-owned, not Go pointers.
	raw := C.malloc(C.size_t(len(options)) * C.size_t(unsafe.Sizeof(uintptr(0))))
	if raw == nil {
		return nil, errors.New("clingo: allocate arguments")
	}
	defer C.free(raw)
	args := unsafe.Slice((**C.char)(raw), len(options))
	for i, option := range options {
		args[i] = C.CString(option)
		defer C.free(unsafe.Pointer(args[i]))
	}
	var ctl *C.clingo_control_t
	if !bool(C.new_control((**C.char)(raw), C.size_t(len(args)), &ctl)) {
		return nil, nativeError("create control")
	}
	return ctl, nil
}

func runNativeSolve(ctx context.Context, ctl *C.clingo_control_t, req Request, assumptions []C.clingo_literal_t) (result Result, err error) {
	var literals *C.clingo_literal_t
	if len(assumptions) > 0 {
		literals = &assumptions[0]
	}
	var handle *C.clingo_solve_handle_t
	mode := C.clingo_solve_mode_bitset_t(C.clingo_solve_mode_yield | C.clingo_solve_mode_async)
	if !bool(C.clingo_control_solve(ctl, mode, literals, C.size_t(len(assumptions)), nil, nil, &handle)) {
		return Result{}, nativeError("start solve")
	}
	defer func() {
		if !bool(C.clingo_solve_handle_close(handle)) {
			err = errors.Join(err, nativeError("close solve"))
		}
		if err == nil && req.StatisticsLevel > 0 {
			result.Statistics, err = copyStatistics(ctl)
		}
		if err != nil {
			result = Result{}
		}
	}()
	result = Result{Status: Unknown, Models: make([]Model, 0)}
	for {
		if e := ctx.Err(); e != nil {
			if !bool(C.clingo_solve_handle_cancel(handle)) {
				return Result{}, errors.Join(e, nativeError("cancel solve"))
			}
			return Result{}, e
		}
		if !bool(C.clingo_solve_handle_resume(handle)) {
			return Result{}, nativeError("resume solve")
		}
		for {
			if e := ctx.Err(); e != nil {
				if !bool(C.clingo_solve_handle_cancel(handle)) {
					return Result{}, errors.Join(e, nativeError("cancel solve"))
				}
				return Result{}, e
			}
			var ready C.bool
			C.clingo_solve_handle_wait(handle, 0.05, &ready)
			if bool(ready) {
				break
			}
		}
		var model *C.clingo_model_t
		if !bool(C.clingo_solve_handle_model(handle, &model)) {
			return Result{}, nativeError("get model")
		}
		if model == nil {
			break
		}
		// Optimization modes can yield more models than Clingo's native model
		// limit counts. Enforce the public result limit independently.
		if len(result.Models) == req.MaxModels {
			if !bool(C.clingo_solve_handle_cancel(handle)) {
				return Result{}, nativeError("stop at model cap")
			}
			result.Status = Satisfiable
			result.Exhausted = false
			return result, nil
		}
		copied, e := copyModel(model)
		if e != nil {
			return Result{}, e
		}
		result.Models = append(result.Models, copied)
	}
	var bits C.clingo_solve_result_bitset_t
	if !bool(C.clingo_solve_handle_get(handle, &bits)) {
		return Result{}, nativeError("get solve result")
	}
	if e := ctx.Err(); e != nil {
		return Result{}, e
	}
	result.Exhausted = bits&C.clingo_solve_result_exhausted != 0
	switch {
	case bits&C.clingo_solve_result_interrupted != 0:
		result.Status = Unknown
		result.Exhausted = false
	case bits&C.clingo_solve_result_satisfiable != 0:
		result.Status = Satisfiable
	case bits&C.clingo_solve_result_unsatisfiable != 0:
		result.Status = Unsatisfiable
	}
	return result, nil
}

func copyModel(model *C.clingo_model_t) (Model, error) {
	show := C.clingo_show_type_bitset_t(C.clingo_show_type_shown)
	var size C.size_t
	if !bool(C.clingo_model_symbols_size(model, show, &size)) {
		return Model{}, nativeError("count model symbols")
	}
	result := Model{Symbols: make([]string, 0), TypedSymbols: make([]Symbol, 0), Cost: make([]int64, 0)}
	var costSize C.size_t
	if !bool(C.clingo_model_cost_size(model, &costSize)) {
		return Model{}, nativeError("count model costs")
	}
	if costSize > 0 {
		costs := make([]C.int64_t, int(costSize))
		if !bool(C.clingo_model_cost(model, &costs[0], costSize)) {
			return Model{}, nativeError("read model costs")
		}
		for _, cost := range costs {
			result.Cost = append(result.Cost, int64(cost))
		}
	}
	var proven C.bool
	if !bool(C.clingo_model_optimality_proven(model, &proven)) {
		return Model{}, nativeError("read model optimality")
	}
	result.OptimalityProven = bool(proven)
	if size == 0 {
		return result, nil
	}
	symbols := make([]C.clingo_symbol_t, int(size))
	if !bool(C.clingo_model_symbols(model, show, &symbols[0], size)) {
		return Model{}, nativeError("read model symbols")
	}
	type entry struct {
		text   string
		symbol Symbol
	}
	entries := make([]entry, 0, len(symbols))
	for _, symbol := range symbols {
		var length C.size_t
		if !bool(C.clingo_symbol_to_string_size(symbol, &length)) {
			return Model{}, nativeError("measure symbol")
		}
		buf := make([]byte, int(length))
		if !bool(C.clingo_symbol_to_string(symbol, (*C.char)(unsafe.Pointer(&buf[0])), length)) {
			return Model{}, nativeError("format symbol")
		}
		typed, err := copySymbol(symbol)
		if err != nil {
			return Model{}, err
		}
		entries = append(entries, entry{string(buf[:len(buf)-1]), typed})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].text < entries[j].text })
	for _, entry := range entries {
		result.Symbols = append(result.Symbols, entry.text)
		result.TypedSymbols = append(result.TypedSymbols, entry.symbol)
	}
	return result, nil
}

func nativeError(op string) error {
	return fmt.Errorf("clingo %s: %s", op, C.GoString(C.clingo_error_message()))
}
