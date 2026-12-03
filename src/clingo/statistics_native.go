//go:build clingo && cgo

package clingo

/*
#include <clingo.h>
*/
import "C"

import "fmt"

func copyStatistics(control *C.clingo_control_t) (map[string]any, error) {
	var stats *C.clingo_statistics_t
	var root C.uint64_t
	if !bool(C.clingo_control_statistics(control, &stats)) {
		return nil, nativeError("get statistics")
	}
	if !bool(C.clingo_statistics_root(stats, &root)) {
		return nil, nativeError("get statistics root")
	}
	value, err := copyStatistic(stats, root)
	if err != nil {
		return nil, err
	}
	result, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("clingo: statistics root is not a map")
	}
	return result, nil
}

func copyStatistic(stats *C.clingo_statistics_t, key C.uint64_t) (any, error) {
	var kind C.clingo_statistics_type_t
	if !bool(C.clingo_statistics_type(stats, key, &kind)) {
		return nil, nativeError("read statistics type")
	}
	switch kind {
	case C.clingo_statistics_type_empty:
		return nil, nil
	case C.clingo_statistics_type_value:
		var value C.double
		if !bool(C.clingo_statistics_value_get(stats, key, &value)) {
			return nil, nativeError("read statistic")
		}
		return float64(value), nil
	case C.clingo_statistics_type_array:
		var size C.size_t
		if !bool(C.clingo_statistics_array_size(stats, key, &size)) {
			return nil, nativeError("count statistics array")
		}
		result := make([]any, 0, int(size))
		for i := C.size_t(0); i < size; i++ {
			var child C.uint64_t
			if !bool(C.clingo_statistics_array_at(stats, key, i, &child)) {
				return nil, nativeError("read statistics array")
			}
			value, err := copyStatistic(stats, child)
			if err != nil {
				return nil, err
			}
			result = append(result, value)
		}
		return result, nil
	case C.clingo_statistics_type_map:
		var size C.size_t
		if !bool(C.clingo_statistics_map_size(stats, key, &size)) {
			return nil, nativeError("count statistics map")
		}
		result := make(map[string]any, int(size))
		for i := C.size_t(0); i < size; i++ {
			var name *C.char
			var child C.uint64_t
			if !bool(C.clingo_statistics_map_subkey_name(stats, key, i, &name)) {
				return nil, nativeError("read statistics key")
			}
			if !bool(C.clingo_statistics_map_at(stats, key, name, &child)) {
				return nil, nativeError("read statistics map")
			}
			value, err := copyStatistic(stats, child)
			if err != nil {
				return nil, err
			}
			result[C.GoString(name)] = value
		}
		return result, nil
	default:
		return nil, fmt.Errorf("clingo: unsupported statistics type %d", kind)
	}
}
