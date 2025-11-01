package puppy

import (
	"strings"
)

func Bark() string {
	return "Woof"
}

func Barks() string {
	return "Woofs! Woof! Woof!"
}

func WhenGrownUp(s string) string {
	return "When the puppy grows up quick it says: " + strings.ToUpper(s)
}
