package main

import (
	"fmt"
	"strings"
)

// Блок шифруемых данных 32 бита
var block [32]uint8

// Обрабатываемый массив
var state [16]uint8

var Nk = 8 // размер ключа 4, 6, 8 (4 - 128, 6 - 192, 8 - 256 )
var Nb = 4
var Nr = 14 // Число раундов (4:11, 6:12, 8:14)

func main() {
	var (
		str_for_key string = "this_iss_keyy_256_bits_for_aes32"
		key256b     [32]uint8
		input       string = "Hello world!"
		encrypted   []uint8
		decrypted   string
	)

	fmt.Println("Исходное сообщение: ", input)

	copy(key256b[:], []uint8(str_for_key))

	InitRcon()

	roundKeys := KeyExpansion(key256b[:])
	encrypted = Encrypt(input, roundKeys)

	fmt.Println("Зашифрованное сообщение: ", encrypted)

	decrypted = Decrypt(encrypted, roundKeys)

	fmt.Println("Расшифрованное сообщение: ", decrypted)

}

func Encrypt(input string, roundKeys []word) []uint8 {
	// Получаем число, которое добавим к длинне, чтобы было кратно 16
	padding := 16 - len(input)%16

	// Формируем срез для разделения
	padded := make([]uint8, len(input)+padding)
	copy(padded, []uint8(input))
	result := make([]uint8, len(padded))

	for i := 0; i < len(padded); i += 16 {
		var block [16]uint8
		copy(block[:], padded[i:i+16])

		encryptedBlock := AES(block, roundKeys)
		copy(result[i:], encryptedBlock[:])
	}

	return result
}

func Decrypt(input []uint8, roundKeys []word) string {
	temp_res := make([]uint8, len(input)) // Инициализируем срез

	for i := 0; i < len(input); i += 16 {
		var block [16]uint8
		copy(block[:], input[i:i+16])

		decryptedBlock := invAES(block, roundKeys)
		copy(temp_res[i:], decryptedBlock[:])
	}

	padding := temp_res[len(temp_res)-1]
	if padding > 0 && padding <= 16 {
		temp_res = temp_res[:len(temp_res)-int(padding)]
	}

	fmt.Println("Расшифрованное сообщение в битах: ", temp_res)

	var sb strings.Builder
	for _, val := range temp_res {
		if val != 0 { // Игнорируем нулевые байты
			sb.WriteByte(val)
		}
	}

	return sb.String()
}

func AES(input [16]uint8, roundKeys []word) [16]uint8 {
	state := input

	state = AddRoundKeys(state, roundKeys[0:Nb])

	for i := 1; i < Nr; i++ {
		state = SubBytes(state)
		state = ShiftRows(state)
		state = MixColumns(state)
		state = AddRoundKeys(state, roundKeys[i*Nb:(i+1)*Nb])
	}

	state = SubBytes(state)
	state = ShiftRows(state)
	state = AddRoundKeys(state, roundKeys[Nr*Nb:(Nr+1)*Nb])

	return state
}

func invAES(input [16]uint8, roundKeys []word) [16]uint8 {
	state := input

	// Начальный раунд
	state = AddRoundKeys(state, roundKeys[Nr*Nb:(Nr+1)*Nb])

	// Основные раунды (в обратном порядке)
	for round := Nr - 1; round > 0; round-- {
		state = InvShiftRows(state)
		state = invSubBytes(state)
		state = AddRoundKeys(state, roundKeys[round*Nb:(round+1)*Nb])
		state = InvMixColumns(state)
	}

	// Финальный раунд
	state = InvShiftRows(state)
	state = invSubBytes(state)
	state = AddRoundKeys(state, roundKeys[0:Nb])

	return state
}

func words_XOR(src_word, dst_word word) word {
	var xored_word word

	for i := 0; i < 4; i++ {
		xored_word.value[i] = src_word.value[i] ^ dst_word.value[i]
	}
	return xored_word
}

// word = [a0, a1, a2, a3]
// result = [a1, a2, a3, a0]
// Циклический сдвиг по сути, rot - смещение
// в лекции оно 1, но на всякйи случай вынес в переменную
func RotWord(w word, rot int) word {
	var result word

	// result[0] = word[(0 + 1) % 4] = word[1]
	// result[1] = word[(1 + 1) % 4] = word[2]
	// ...
	// result[3] = word[(3 + 1) % 4] = word[0]
	for i := 0; i < 4; i++ {
		result.value[i] = w.value[(i+rot)%4]
	}
	return result
}

// [a0, a1, a2, a3] = [SBox(a0), ... , SBox(a3)]
func SubWord(w word) word {
	len := len(w.value)
	var res word

	for i := 0; i < len; i++ {
		res.value[i] = Sbox(w.value[i])
	}

	return res
}

func KeyExpansion(key256 []uint8) []word {
	i := 0
	words := make([]word, Nb*(Nr+1))
	var temp word

	// Заполнение первых 8 слов частями ключа
	for i < Nk {
		words[i].add(key256[4*i], key256[4*i+1], key256[4*i+2], key256[4*i+3])
		i++
	}

	// Генерация самого ключа
	for i := Nk; i < Nb*(Nr+1); i++ {
		temp = words[i-1]

		// Если i кратно Nk (в случае 256 это 8), то
		// Применяется SubWord(RotWord(temp)) XOR Rcon[i/Nk]
		// Т.е. цикл.сдвиг на 1, затем подстановка в Sbox, затем XOR с Rcon[i/Nk]
		// Для 256, Nb * (Nr - 1) = 4 * (14 - 1) = 52 раунда.
		// Деление i/Nk нужно, чтобы получить правильный байт
		// Т.е. каждые 8 итераций сменяется значение константы
		if i%Nk == 0 {
			temp = words_XOR(SubWord(RotWord(temp, 1)), Rcon[i/Nk])
		} else if (Nk > 6) && (i%Nk == 4) {
			temp = SubWord(temp)
		}
		words[i] = words_XOR(words[i-Nk], temp)

	}
	return words
}

// XOR элементов state с раундовыми ключами
func AddRoundKeys(state [16]uint8, RoundKey []word) [16]uint8 {
	var result [16]uint8
	var temp [16]uint8

	// преобразование в одномерный массив
	// i = 0, j = 0; temp[0] = key[0].value[0]
	// i = 1, j = 3; temp[7] = key[1].value[3]
	// i = 3, j = 3; temp[15] = key[3].value[3]
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			temp[j+4*i] = RoundKey[i].value[j]
		}
	}

	// XOR
	for i, val := range state {
		result[i] = val ^ temp[i]
	}

	return result
}

// Подстановка в Sbox всех элементов State, ничего более этого
func SubBytes(state [16]uint8) [16]uint8 {
	var result [16]uint8

	for i, val := range state {
		result[i] = Sbox(val)
	}

	return result
}

// Циклический сдвиг внутри state
// Если представить state в виде матрицы 4 на 4, то
// В каждой строке он сдвинет влево на количество позиций, равное номеру строки
//
// Можно было сделать реализацию проще, но у меня уже был готов циклический сдвиг
// по сути в RotWord, так что я не стал запариваться)
func ShiftRows(state [16]uint8) [16]uint8 {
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
		temp[i] = RotWord(word, i)
	}

	// Преобразование обратно
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			result[j+4*i] = temp[i].value[j]
		}
	}

	return result
}

func MixColumns(state [16]uint8) [16]uint8 {
	var result [16]uint8

	for i := 0; i < 4; i++ {
		byte0 := state[i]
		byte1 := state[i+4]
		byte2 := state[i+8]
		byte3 := state[i+12]

		result[i] = m02[byte0] ^ m03[byte1] ^ byte2 ^ byte3
		result[i+4] = byte0 ^ m02[byte1] ^ m03[byte2] ^ byte3
		result[i+8] = byte0 ^ byte1 ^ m02[byte2] ^ m03[byte3]
		result[i+12] = m03[byte0] ^ byte1 ^ byte2 ^ m02[byte3]
	}

	return result
}
