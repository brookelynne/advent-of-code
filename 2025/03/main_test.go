package main

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_Part1(t *testing.T) {
	const exampleExpected = 357
	if c := Part1(getLocalFile(exampleFilename)); c != exampleExpected {
		t.Errorf("Expected %d, got %d", exampleExpected, c)
	}
	const inputExpected = 17144
	if c := Part1(getLocalFile(inputFilename)); c != inputExpected {
		t.Errorf("Expected %d, got %d", inputExpected, c)
	}
}

func Test_ComparePart1_Part2(t *testing.T) {
	// Find the line(s) in inputFile where part 1 and part 2 differ.
	input := getLocalFile(inputFilename)
	for i, line := range bytes.Split(input, []byte{newline}) {
		if diff := cmp.Diff(Part1(line), Part2(line, 2)); diff != "" {
			t.Errorf("Line %d differs between part 1 and part 2 (-want +got):\n%s", i+1, diff)
		}
	}
}

func Test_Part2(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		figures int
		want    int
	}{
		{
			name:    "example (2 figures)",
			input:   getLocalFile(exampleFilename),
			figures: 2,
			want:    357,
		},
		{
			name:    "example (12 figures)",
			input:   getLocalFile(exampleFilename),
			figures: 12,
			want:    3121910778619,
		},
		{
			name:    "last line of example",
			input:   []byte("818181911112111"),
			figures: 2,
			want:    92,
		},
		{
			name:    "third line of example",
			input:   []byte("234234234234278"),
			figures: 12,
			want:    434234234278,
		},
		{
			name:    "first line of input",
			input:   []byte("1222222312332225132221222322223222212123112122221122321222132212122312222221212112222322211112122222"),
			figures: 2,
			want:    53,
		},
		{
			name:    "second line of input",
			input:   []byte("1345446423422232333442846252125241622734244225359323445433441754253232142272634482426733122226243425"),
			figures: 2,
			want:    98,
		},
		{
			name:    "third line of input",
			input:   []byte("4577785646656747466375765575483456466553659534557243455743516567366564563657487644966426447385374456"),
			figures: 2,
			want:    99,
		},
		{
			name:    "fourth line of input",
			input:   []byte("8222241222244832332283327241231524722223244352322232213522125242245322283224432151246355541722522324"),
			figures: 2,
			want:    88,
		},
		{
			name:    "18th line of input",
			input:   []byte("3847153424154522215342336613544333655363532363224243424235531432231232223355334226233328533731422324"),
			figures: 2,
			want:    88,
		},
		{
			name:    "96th line of input",
			input:   []byte("4934444334224443372221124142644262554522744457423252263443334244444343254241357354442425444244434244"),
			figures: 2,
			want:    97,
		},
		{
			name:    "last line of input",
			input:   []byte("5434443545444364645323442442456213744146245265734444415252259444643332333464442244443545345639431334"),
			figures: 2,
			want:    99,
		},
		{
			name:    "increment up and down by 1",
			input:   []byte("123456789876543210"),
			figures: 2,
			want:    98,
		},
		{
			name:    "increment up and down by 1",
			input:   []byte("1232123212712312231266"),
			figures: 2,
			want:    76,
		},
		{
			name:    "increment down and up by 1",
			input:   []byte("9876543210123456789"),
			figures: 2,
			want:    99,
		},
		{
			name:    "increment up and down and up by 1",
			input:   []byte("012345678987654321012345678"),
			figures: 2,
			want:    98,
		},
		{
			name:    "spaced out",
			input:   []byte("811111177711111119"),
			figures: 3,
			want:    879,
		},
		{
			name:    "empty",
			input:   []byte(""),
			figures: 3,
			want:    0,
		},
		{
			name:    "input (2 figures)",
			input:   getLocalFile(inputFilename),
			figures: 2,
			want:    17144,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if c := Part2(tt.input, tt.figures); c != tt.want {
				t.Errorf("Expected %d, got %d", tt.want, c)
			}
		})
	}
}

func Test_GetInteger(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  int
	}{
		{
			name:  "123",
			input: []byte{'1', '2', '3'},
			want:  123,
		},
		{
			"3214132", []byte{'3', '2', '1', '4', '1', '3', '2'}, 3214132,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getInteger(tt.input...); got != tt.want {
				t.Errorf("getInteger() = %v, want %v", got, tt.want)
			}
		})
	}
}
