package edlib

import (
	"reflect"
	"slices"
	"testing"
)

func TestShingle(t *testing.T) {
	type args struct {
		str string
		k   int
	}
	tests := []struct {
		name string
		args args
		want map[string]int
	}{
		{"shingle 1", args{"Radiohead", 2}, map[string]int{"Ra": 1, "ad": 2, "di": 1, "ea": 1, "he": 1, "io": 1, "oh": 1}},
		{"shingle 1-1", args{"Radiohead", 3}, map[string]int{"Rad": 1, "adi": 1, "dio": 1, "ead": 1, "hea": 1, "ioh": 1, "ohe": 1}},
		{"shingle 2", args{"I love horror movies", 2}, map[string]int{" h": 1, " l": 1, " m": 1, "I ": 1, "e ": 1, "es": 1, "ho": 1, "ie": 1, "lo": 1, "mo": 1, "or": 2, "ov": 2, "r ": 1, "ro": 1, "rr": 1, "ve": 1, "vi": 1}},
		{"shingle 3", args{"私の名前はジョンです", 2}, map[string]int{"です": 1, "の名": 1, "はジ": 1, "ジョ": 1, "ョン": 1, "ンで": 1, "前は": 1, "名前": 1, "私の": 1}},
		{"shingle 4", args{"🙂😄🙂😄 😄🙂😄", 2}, map[string]int{" 😄": 1, "😄 ": 1, "😄🙂": 2, "🙂😄": 3}},
		{"shingle 5", args{"", 100}, make(map[string]int)},
		{"shingle 6", args{"hello", 0}, make(map[string]int)},
		{"shingle negative k", args{"hello", -1}, make(map[string]int)},
		{"shingle 7", args{"四畳半神話大系", 7}, map[string]int{"四畳半神話大系": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Shingle(tt.args.str, tt.args.k)
			eq := reflect.DeepEqual(got, tt.want)
			if !eq {
				t.Errorf("Shingle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShingleSlice(t *testing.T) {
	type args struct {
		str string
		k   int
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{"shingle slice", args{"aab", 2}, []string{"aa", "ab"}},
		{"shingle slice empty string", args{"", 2}, nil},
		{"shingle slice zero k", args{"hello", 0}, nil},
		{"shingle slice negative k", args{"hello", -1}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShingleSlice(tt.args.str, tt.args.k)
			slices.Sort(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ShingleSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShingleSimilarityNegativeSplitLength(t *testing.T) {
	similarities := map[string]func(str1, str2 string, splitLength int) float32{
		"Jaccard":      JaccardSimilarity,
		"Cosine":       CosineSimilarity,
		"SorensenDice": SorensenDiceCoefficient,
		"Qgram":        QgramSimilarity,
	}
	for name, similarity := range similarities {
		t.Run(name, func(t *testing.T) {
			if got := similarity("abc", "abc", -1); got != 1 {
				t.Errorf("%s(abc, abc, -1) = %v, want 1", name, got)
			}
			if got := similarity("abc", "abd", -1); got != 0 {
				t.Errorf("%s(abc, abd, -1) = %v, want 0", name, got)
			}
		})
	}
}
