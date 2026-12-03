//go:build clingo && cgo

package clingo

/*
#include <stdlib.h>
#include <clingo.h>
static bool add_part(clingo_control_t *c, char *name, char **args, size_t n, char *program) {
 return clingo_control_add(c,name,(char const * const *)args,n,program);
}
*/
import "C"

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unsafe"
)

type nativeControl struct {
	ctl    *C.clingo_control_t
	level  int
	solved bool
}

func newBackend(o ControlOptions) (controlBackend, error) {
	ctl, err := createControl(Request{MaxModels: 1, Options: o.Options, StatisticsLevel: o.StatisticsLevel})
	if err != nil {
		return nil, err
	}
	return &nativeControl{ctl: ctl, level: o.StatisticsLevel}, nil
}
func (n *nativeControl) close() { C.clingo_control_free(n.ctl) }

func (n *nativeControl) add(name string, params []string, program string) error {
	n.solved = false
	cname, body := C.CString(name), C.CString(program)
	defer C.free(unsafe.Pointer(cname))
	defer C.free(unsafe.Pointer(body))
	var raw unsafe.Pointer
	if len(params) > 0 {
		raw = C.malloc(C.size_t(len(params)) * C.size_t(unsafe.Sizeof(uintptr(0))))
		defer C.free(raw)
		args := unsafe.Slice((**C.char)(raw), len(params))
		for i, p := range params {
			args[i] = C.CString(p)
			defer C.free(unsafe.Pointer(args[i]))
		}
	}
	if !bool(C.add_part(n.ctl, cname, (**C.char)(raw), C.size_t(len(params)), body)) {
		return nativeError("add part")
	}
	n.solved = false
	return nil
}
func (n *nativeControl) ground(parts []Part) error {
	n.solved = false
	raw := C.calloc(C.size_t(len(parts)), C.size_t(unsafe.Sizeof(C.clingo_part_t{})))
	defer C.free(raw)
	native := unsafe.Slice((*C.clingo_part_t)(raw), len(parts))
	for i, p := range parts {
		name := C.CString(p.Name)
		defer C.free(unsafe.Pointer(name))
		native[i].name = name
		native[i].size = C.size_t(len(p.Parameters))
		if len(p.Parameters) > 0 {
			mem := C.malloc(C.size_t(len(p.Parameters)) * C.size_t(unsafe.Sizeof(C.clingo_symbol_t(0))))
			defer C.free(mem)
			native[i].params = (*C.clingo_symbol_t)(mem)
			args := unsafe.Slice((*C.clingo_symbol_t)(mem), len(p.Parameters))
			for j, s := range p.Parameters {
				v, err := nativeSymbol(s)
				if err != nil {
					return err
				}
				args[j] = v
			}
		}
	}
	if !bool(C.clingo_control_ground(n.ctl, (*C.clingo_part_t)(raw), C.size_t(len(parts)), nil, nil)) {
		return nativeError("ground parts")
	}
	n.solved = false
	return nil
}

func nativeSymbol(s Symbol) (out C.clingo_symbol_t, err error) {
	switch s.Type {
	case SymbolNumber:
		C.clingo_symbol_create_number(C.int(s.Number), &out)
	case SymbolInfimum:
		C.clingo_symbol_create_infimum(&out)
	case SymbolSupremum:
		C.clingo_symbol_create_supremum(&out)
	case SymbolString:
		if strings.ContainsRune(s.String, 0) {
			return out, ErrInvalidRequest
		}
		v := C.CString(s.String)
		defer C.free(unsafe.Pointer(v))
		if !bool(C.clingo_symbol_create_string(v, &out)) {
			return out, nativeError("create string")
		}
	case SymbolFunction:
		if strings.ContainsRune(s.Name, 0) {
			return out, ErrInvalidRequest
		}
		name := C.CString(s.Name)
		defer C.free(unsafe.Pointer(name))
		args := make([]C.clingo_symbol_t, len(s.Arguments))
		for i, a := range s.Arguments {
			v, e := nativeSymbol(a)
			if e != nil {
				return out, e
			}
			args[i] = v
		}
		var ptr *C.clingo_symbol_t
		if len(args) > 0 {
			ptr = &args[0]
		}
		if !bool(C.clingo_symbol_create_function(name, ptr, C.size_t(len(args)), C.bool(s.Positive), &out)) {
			return out, nativeError("create function")
		}
	default:
		return out, ErrInvalidRequest
	}
	return
}
func (n *nativeControl) lookup(s Symbol, external bool) (literal C.clingo_literal_t, err error) {
	sym, err := nativeSymbol(s)
	if err != nil {
		return 0, err
	}
	var atoms *C.clingo_symbolic_atoms_t
	if !bool(C.clingo_control_symbolic_atoms(n.ctl, &atoms)) {
		return 0, nativeError("symbolic atoms")
	}
	var it, end C.clingo_symbolic_atom_iterator_t
	if !bool(C.clingo_symbolic_atoms_find(atoms, sym, &it)) {
		return 0, nativeError("find atom")
	}
	if !bool(C.clingo_symbolic_atoms_end(atoms, &end)) {
		return 0, nativeError("end atoms")
	}
	var equal C.bool
	if !bool(C.clingo_symbolic_atoms_iterator_is_equal_to(atoms, it, end, &equal)) {
		return 0, nativeError("compare atoms")
	}
	if bool(equal) {
		return 0, ErrUnknownAtom
	}
	if external {
		var ext C.bool
		if !bool(C.clingo_symbolic_atoms_is_external(atoms, it, &ext)) {
			return 0, nativeError("is external")
		}
		if !bool(ext) {
			return 0, ErrNotExternal
		}
	}
	if !bool(C.clingo_symbolic_atoms_literal(atoms, it, &literal)) {
		return 0, nativeError("atom literal")
	}
	return
}
func (n *nativeControl) assign(s Symbol, v TruthValue) error {
	lit, err := n.lookup(s, true)
	if err != nil {
		return err
	}
	if !bool(C.clingo_control_assign_external(n.ctl, lit, C.clingo_truth_value_t(v))) {
		return nativeError("assign external")
	}
	n.solved = false
	return nil
}
func (n *nativeControl) release(s Symbol) error {
	lit, err := n.lookup(s, true)
	if err != nil {
		return err
	}
	if !bool(C.clingo_control_release_external(n.ctl, lit)) {
		return nativeError("release external")
	}
	n.solved = false
	return nil
}
func (n *nativeControl) solve(ctx context.Context, o SolveOptions) (Result, error) {
	assumptions := make([]C.clingo_literal_t, 0, len(o.Assumptions))
	for _, a := range o.Assumptions {
		lit, err := n.lookup(a.Symbol, false)
		if err != nil {
			return Result{}, err
		}
		if !a.Positive {
			lit = -lit
		}
		assumptions = append(assumptions, lit)
	}
	var cfg *C.clingo_configuration_t
	var root, key C.clingo_id_t
	if !bool(C.clingo_control_configuration(n.ctl, &cfg)) {
		return Result{}, nativeError("configuration")
	}
	if !bool(C.clingo_configuration_root(cfg, &root)) {
		return Result{}, nativeError("configuration root")
	}
	path := C.CString("solve.models")
	defer C.free(unsafe.Pointer(path))
	if !bool(C.clingo_configuration_map_at(cfg, root, path, &key)) {
		return Result{}, nativeError("model cap key")
	}
	value := C.CString(strconv.Itoa(o.MaxModels))
	defer C.free(unsafe.Pointer(value))
	if !bool(C.clingo_configuration_value_set(cfg, key, value)) {
		return Result{}, nativeError("set model cap")
	}
	n.solved = false
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	r, err := runNativeSolve(ctx, n.ctl, Request{MaxModels: o.MaxModels, StatisticsLevel: n.level}, assumptions)
	n.solved = err == nil
	return r, err
}
func (n *nativeControl) statistics() (map[string]any, error) {
	if !n.solved {
		return nil, fmt.Errorf("%w: no current completed solve", ErrInvalidRequest)
	}
	return copyStatistics(n.ctl)
}
func (n *nativeControl) atoms() ([]SymbolicAtom, error) {
	var atoms *C.clingo_symbolic_atoms_t
	if !bool(C.clingo_control_symbolic_atoms(n.ctl, &atoms)) {
		return nil, nativeError("symbolic atoms")
	}
	var it, end C.clingo_symbolic_atom_iterator_t
	if !bool(C.clingo_symbolic_atoms_begin(atoms, nil, &it)) {
		return nil, nativeError("begin atoms")
	}
	if !bool(C.clingo_symbolic_atoms_end(atoms, &end)) {
		return nil, nativeError("end atoms")
	}
	out := []SymbolicAtom{}
	for {
		var equal C.bool
		if !bool(C.clingo_symbolic_atoms_iterator_is_equal_to(atoms, it, end, &equal)) {
			return nil, nativeError("compare atoms")
		}
		if bool(equal) {
			return out, nil
		}
		var raw C.clingo_symbol_t
		var fact, ext C.bool
		if !bool(C.clingo_symbolic_atoms_symbol(atoms, it, &raw)) {
			return nil, nativeError("atom symbol")
		}
		if !bool(C.clingo_symbolic_atoms_is_fact(atoms, it, &fact)) {
			return nil, nativeError("is fact")
		}
		if !bool(C.clingo_symbolic_atoms_is_external(atoms, it, &ext)) {
			return nil, nativeError("is external")
		}
		s, err := copySymbol(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, SymbolicAtom{Symbol: s, Fact: bool(fact), External: bool(ext)})
		if !bool(C.clingo_symbolic_atoms_next(atoms, it, &it)) {
			return nil, nativeError("next atom")
		}
	}
}
