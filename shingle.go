package edlib

// Shingle Find the k-gram of a string for a given k
// Takes a string and an integer as parameters and return a map.
// Returns an empty map if the string is empty or if k is not positive
func Shingle(s string, k int) map[string]int {
	m := make(map[string]int)
	if s != "" && k > 0 {
		runeS := []rune(s)

		for i := 0; i < len(runeS)-k+1; i++ {
			m[string(runeS[i:i+k])]++
		}
	}
	return m
}

// ShingleSlice Find the k-gram of a string for a given k
// Takes a string and an integer as parameters and return a slice.
// Returns an empty slice if the string is empty or if k is not positive
func ShingleSlice(s string, k int) []string {
	var out []string
	m := make(map[string]int)
	if s != "" && k > 0 {
		runeS := []rune(s)
		for i := 0; i < len(runeS)-k+1; i++ {
			m[string(runeS[i:i+k])]++
		}
		for k := range m {
			out = append(out, k)
		}
	}
	return out
}

// Return 1 if both strings are equal and 0 otherwise. Used when a similarity
// index can't be computed because there is nothing to compare, such as a
// string shorter than the shingle length.
func exactSimilarity(str1, str2 string) float32 {
	if str1 == str2 {
		return 1
	}
	return 0
}
