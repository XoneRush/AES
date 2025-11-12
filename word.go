package main

type word struct {
	value [4]uint8
}

func (w *word) add(first uint8, second uint8, third uint8, fourth uint8) {
	w.value[0] = first
	w.value[1] = second
	w.value[2] = third
	w.value[3] = fourth
}
