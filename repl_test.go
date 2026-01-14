package main

import "testing"

func TestCleanInPut(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Water-type Pokemon are the best!",
			expected: []string{"water-type", "pokemon", "are", "the", "best!"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		actualLen := len(actual)
		expectedLen := len(c.expected)
		if actualLen != expectedLen {
			t.Errorf("Actual length '%d' != expected length '%d'", actualLen, expectedLen)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("word '%s' does not match expected word '%s'", word, expectedWord)
			}
		}
	}
}
