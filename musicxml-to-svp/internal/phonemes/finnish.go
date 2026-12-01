package phonemes

func newFinnish() *Converter {
	return &Converter{
		selectLangs: func(word string) []string {
			return []string{"german"}
		},
		vowels: "aeiouyäö",
		tables: map[string]*phoneTable{
			"german": finnishXSAMPA,
		},
		words: map[string]Result{},
	}
}

var finnishXSAMPA = &phoneTable{
	digraphs: map[string][]string{
		"ng": {"N"},
		"nk": {"N", "k"},
	},
	singles: map[rune]string{
		// Vowels
		'a': "A",
		'e': "e",
		'i': "i",
		'o': "o",
		'u': "u",
		'y': "y",
		'ä': "{",
		'ö': "2",

		// Consonants
		'b': "b",
		'c': "k",
		'd': "d",
		'f': "f",
		'g': "g",
		'h': "h",
		'j': "j",
		'k': "k",
		'l': "l",
		'm': "m",
		'n': "n",
		'p': "p",
		'r': "r",
		's': "s",
		't': "t",
		'v': "v",
		'w': "v",
		'z': "z",
	},
}