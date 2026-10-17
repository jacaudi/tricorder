package a

func show(e any) {}

func shown(longName, b int) {
	show(longName + b)                                          // want `print longName \+ b`
	show(longName + longName + longName + longName + longName) // want `print …`
	show("éééééééééééééééééééééééééééééééééééééé")                     // want `print "éééééééééééééééééééééééééééééééééééééé"`
}
