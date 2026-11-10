package a

func BlockDdos() int { return 1 } // want `^BlockDdos spells Ddos; write BlockDDoS \(Google style: initialisms\)$`

func DdosLimit() int { return 2 } // want `^DdosLimit spells Ddos; write DDoSLimit \(Google style: initialisms\)$`

func antiDDOS() int { return 3 } // want `^antiDDOS spells DDOS; write antiDDoS \(Google style: initialisms\)$`

func AntiDdos() int { return 4 } // want `^AntiDdos spells Ddos; write AntiDDoS \(Google style: initialisms\)$`

func Ddos() int { return 5 } // want `^Ddos spells Ddos; write DDoS \(Google style: initialisms\)$`

func DDOSAttack() int { return 6 } // want `^DDOSAttack spells DDOS; write DDoSAttack \(Google style: initialisms\)$`

func DDosAttack() int { return 7 } // want `^DDosAttack spells DDos; write DDoSAttack \(Google style: initialisms\)$`

func DdoSAttack() int { return 8 } // want `^DdoSAttack spells DdoS; write DDoSAttack \(Google style: initialisms\)$`

func dDoSLimit() int { return 9 } // want `^dDoSLimit spells dDoS; write ddosLimit \(Google style: initialisms\)$`

func DDOS() int { return 10 } // want `^DDOS spells DDOS; write DDoS \(Google style: initialisms\)$`

// The fix keeps the underscore: renaming is only for the initialism.
func anti_Ddos() int { return 11 } // want `^anti_Ddos spells Ddos; write anti_DDoS \(Google style: initialisms\)$`

// Only the first misspelt DDoS is named.
func DdosThenDdos() int { return 12 } // want `^DdosThenDdos spells Ddos; write DDoSThenDdos \(Google style: initialisms\)$`

// Correct spellings.
func DDoSAttack() int { return 13 }

func ddosLimit() int { return 14 }

func ddos() int { return 15 }

func DDoS() int { return 16 }

// Leading underscore: unexported, and DDoS is its first word.
func _DDoSAttack() int { return 27 }

func antiDDoS() int { return 17 }

func AntiDDoSLimit() int { return 18 }

// Not the word ddos.
func ddoses() int { return 19 }

func Ddoser() int { return 20 }

func AddOS() int { return 21 }

func addos() int { return 22 }

func antiddos() int { return 23 }

func x_ddos() int { return 24 } // want `^x_ddos spells ddos; write x_DDoS \(Google style: initialisms\)$`

// Only the first word of a name is "first": ddos after an underscore-led first
// word is still right, and a second ddos is fixed in place.
func _ddosX() int { return 28 }

func ddos_ddos() int { return 29 } // want `^ddos_ddos spells ddos; write ddos_DDoS \(Google style: initialisms\)$`

func Dos() int { return 25 }

func D() int { return 26 }

var _ = []func() int{_ddosX, ddos_ddos, _DDoSAttack, ddos, ddosLimit, ddoses, addos, antiddos, x_ddos}
