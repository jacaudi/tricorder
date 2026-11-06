package fixture

// ptrparamGreet reads name only as *name; ptrparam wants a string.
func ptrparamGreet(name *string) string {
	return "hello " + *name
}
