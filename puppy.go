package puppy

func Bark() string {
	return "Woof!"
}

func Barks(n int) string {
	barks := ""
	for i := 0; i < n; i++ {
		barks += "Woof!"
	}

	return barks
}
