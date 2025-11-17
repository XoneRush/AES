package main

func InvShiftRows(state [16]uint8) [16]uint8 {
	var result [16]uint8

	// Преобразование state в двумерный массив слов, чтобы затем сделать циклический сдвиг с каждым из них
	var temp [4]word
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			temp[i].value[j] = state[j+4*i]
		}
	}

	// Циклический сдвиг
	for i, word := range temp {
		temp[i] = InvRotWord(word, i)
	}

	// Преобразование обратно
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			result[j+4*i] = temp[i].value[j]
		}
	}

	return result
}

// Подстановка в InvSbox всех элементов State, ничего более этого
func invSubBytes(state [16]uint8) [16]uint8 {
	var result [16]uint8

	for i, val := range state {
		result[i] = InvSbox(val)
	}

	return result
}

func InvMixColumns(state [16]uint8) [16]uint8 {
	var result [16]uint8

	for i := 0; i < 4; i++ {
		byte0 := state[i]
		byte1 := state[i+4]
		byte2 := state[i+8]
		byte3 := state[i+12]

		result[i] = m0e[byte0] ^ m0b[byte1] ^ m0d[byte2] ^ m09[byte3]
		result[i+4] = m09[byte0] ^ m0e[byte1] ^ m0b[byte2] ^ m0d[byte3]
		result[i+8] = m0d[byte0] ^ m09[byte1] ^ m0e[byte2] ^ m0b[byte3]
		result[i+12] = m0b[byte0] ^ m0d[byte1] ^ m09[byte2] ^ m0e[byte3]
	}

	return result
}

// Циклический сдвиг вдругую сторону
func InvRotWord(w word, rot int) word {
	var result word

	for i := 0; i < 4; i++ {
		result.value[(i+rot)%4] = w.value[i]
	}
	return result
}
