//go:build clingo && cgo

package clingo

/*
#include <clingo.h>
*/
import "C"

import "unsafe"

func copySymbol(raw C.clingo_symbol_t) (Symbol, error) {
	var result Symbol
	switch C.clingo_symbol_type(raw) {
	case C.clingo_symbol_type_infimum:
		result.Type = SymbolInfimum
	case C.clingo_symbol_type_supremum:
		result.Type = SymbolSupremum
	case C.clingo_symbol_type_number:
		result.Type = SymbolNumber
		var n C.int
		if !bool(C.clingo_symbol_number(raw, &n)) {
			return Symbol{}, nativeError("read symbol number")
		}
		result.Number = int32(n)
	case C.clingo_symbol_type_string:
		result.Type = SymbolString
		var value *C.char
		if !bool(C.clingo_symbol_string(raw, &value)) {
			return Symbol{}, nativeError("read symbol string")
		}
		result.String = C.GoString(value)
	case C.clingo_symbol_type_function:
		result.Type = SymbolFunction
		var name *C.char
		var positive C.bool
		var args *C.clingo_symbol_t
		var size C.size_t
		if !bool(C.clingo_symbol_name(raw, &name)) {
			return Symbol{}, nativeError("read symbol name")
		}
		if !bool(C.clingo_symbol_is_positive(raw, &positive)) {
			return Symbol{}, nativeError("read symbol sign")
		}
		if !bool(C.clingo_symbol_arguments(raw, &args, &size)) {
			return Symbol{}, nativeError("read symbol arguments")
		}
		result.Name = C.GoString(name)
		result.Positive = bool(positive)
		for _, arg := range unsafe.Slice(args, int(size)) {
			value, err := copySymbol(arg)
			if err != nil {
				return Symbol{}, err
			}
			result.Arguments = append(result.Arguments, value)
		}
	default:
		return Symbol{}, nativeError("unknown symbol type")
	}
	return result, nil
}
