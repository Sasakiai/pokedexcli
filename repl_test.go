package main

import "testing"

func TestCleanInput(t *testing.T) {
	type test struct {
		input    string
		expected []string
	}

	cases := []test{
		{
			input:    "   hello  world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "   hI   ThEre   HoW  ARE  u ",
			expected: []string{"hi", "there", "how", "are", "u"},
		},
		{
			input:    "   have    YOU   EVER    thought   abOuT  AnY   OF thiS  ",
			expected: []string{"have", "you", "ever", "thought", "about", "any", "of", "this"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("lengths don't match, '%v' vs '%v", len(c.expected), len(actual))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("cleanInput(%v) == %v, expected: %v", c.input, actual, c.expected)
			}
		}
	}
}
