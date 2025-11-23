package data

import (
	"fmt"
	"strconv"
)

type Runtime int32

// Note: The rule about pointers vs. values for receivers is that value methods can be invoked on
// pointers and values, but pointer methods can only be invoked on pointers.
func (r Runtime) MarshalJSON() ([]byte, error) {
	jsonValue := fmt.Sprintf("%d mins", r)
	quotedJSONValue := strconv.Quote(jsonValue)
	return []byte(quotedJSONValue), nil
}
