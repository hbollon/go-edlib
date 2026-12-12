package edlib

import (
	"strings"
)

// JaccardSimilarity compute the jaccard similarity coeffecient between two strings
// Takes two strings as parameters, a split length which define the k-gram single length
// (if zero split string on whitespaces) and return an index.
func JaccardSimilarity(str1, str2 string, splitLength int) float32 {
	if str1 == "" || str2 == "" {
		return exactSimilarity(str1, str2)
	}

	// Split string before rune conversion for jaccard calculation
	// If splitLength == 0 then split on whitespaces
	// Else use shingle algorithm
	var splittedStr1, splittedStr2 []string
	if splitLength == 0 {
		splittedStr1 = strings.Split(str1, " ")
		splittedStr2 = strings.Split(str2, " ")
	} else {
		splittedStr1 = ShingleSlice(str1, splitLength)
		splittedStr2 = ShingleSlice(str2, splitLength)
	}
	// Strings shorter than the split length have no shingle to compare
	if len(splittedStr1) == 0 || len(splittedStr2) == 0 {
		return exactSimilarity(str1, str2)
	}

	// Create union keywords slice between input strings
	unionStr := union(splittedStr1, splittedStr2)

	// Size of the intersection, repeated words count once
	size1 := len(union(splittedStr1, nil))
	size2 := len(union(splittedStr2, nil))
	jacc := float32(size1 + size2 - len(unionStr))

	return jacc / float32(len(unionStr))
}
