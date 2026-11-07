package fixture

import "os"

// ifassignLabel assigns label in both branches; ifassign wants the else value
// first and no else.
func ifassignLabel(ok bool) string {
	var label string
	if ok {
		label = "yes"
	} else {
		label = "no"
	}
	return label
}

// ifassignRemove declares err one statement before the only if that uses it;
// ifassign wants if-init.
func ifassignRemove(name string) error {
	err := os.Remove(name)
	if err != nil {
		return err
	}
	return nil
}
