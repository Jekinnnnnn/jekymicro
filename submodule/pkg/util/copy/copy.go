package copy

import (
	"fmt"
	"reflect"
)

func CopyStructWithFieldNameFilter(src interface{}, dst interface{}, filter []string) error {
	dRv := reflect.ValueOf(dst)
	if dRv.Kind() != reflect.Ptr || dRv.IsNil() {
		return fmt.Errorf("dst must be a pointer and not nil")
	}
	dRt := reflect.TypeOf(dst).Elem()
	dRv = dRv.Elem()

	if len(filter) == 0 {
		return fmt.Errorf("empty field name filter slice")
	}
	sRt := reflect.TypeOf(src)
	sRv := reflect.ValueOf(src)
	if sRv.Kind() == reflect.Ptr {
		sRv = sRv.Elem()
		sRt = sRt.Elem()
	}
	if sRt != dRt {
		return fmt.Errorf("type of src and dst are different")
	}
	for _, name := range filter {
		filed := sRv.FieldByName(name)
		if filed == (reflect.Value{}) {
			return fmt.Errorf("invalid filter, name '%s' not exists", name)
		}
		dRv.FieldByName(name).Set(filed)
	}
	return nil
}
