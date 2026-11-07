package fixture

// YodaconstLimit is the largest allowed size.
const YodaconstLimit = 10

// YodaconstAtLimit puts the constant before the variable; yodaconst wants the
// variable first.
func YodaconstAtLimit(n int) bool {
	return YodaconstLimit == n
}
