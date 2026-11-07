// Package up003 shows underscores in identifiers.
package up003

// Snake_type is a fixture type.
type Snake_type struct { // UP-3: type name
	Field_name int // UP-3: struct field
}

// Field_value returns the field.
func (s Snake_type) Field_value() int { return s.Field_name } // UP-3: method name

// Package_const is a constant.
const Package_const = 1 // UP-3: const

// Do_thing adds one.
func Do_thing( //nolint:tricorder // linebreak: incidental, not UP-98 evidence; UP-3: func name
	max_count int, // UP-3: parameter
) int {
	local_total := max_count + Package_const // UP-3: local var
	return local_total
}
