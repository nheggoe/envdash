package util

import (
	"strconv"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

func TestFoldLeft(t *testing.T) {
	type args[A any, B any] struct {
		as  []A
		acc B
		f   func(acc B, next A) B
	}
	type testCase[A any, B any] struct {
		name string
		args args[A, B]
		want B
	}
	tests := []testCase[string, string]{
		{
			name: "concat a list of string",
			args: args[string, string]{
				as:  []string{"Hello ", "world"},
				acc: "",
				f: func(acc string, next string) string {
					return acc + next
				},
			},
			want: "Hello world",
		},
		{
			name: "concat a list of empty string should yield empty string",
			args: args[string, string]{
				as:  make([]string, 2),
				acc: "",
				f: func(acc string, next string) string {
					return acc + next
				},
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, FoldLeft(tt.args.as, tt.args.acc, tt.args.f), "FoldLeft(%v, %v, %v)", tt.args.as, tt.args.acc, tt.args.f)
		})
	}
	tests2 := []testCase[string, []string]{
		{
			name: "reverse list",
			args: args[string, []string]{
				as:  []string{"hello", "world"},
				acc: nil,
				f: func(acc []string, next string) []string {
					return append([]string{next}, acc...)
				},
			},
			want: []string{"world", "hello"},
		},
	}
	for _, tt := range tests2 {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FoldLeft(tt.args.as, tt.args.acc, tt.args.f), "FoldLeft(%v, %v, %v)", tt.args.as, tt.args.acc, tt.args.f)
		})
	}
}

func TestForAll(t *testing.T) {
	type args[A any] struct {
		as        []A
		predicate func(next A) bool
	}
	type testCase[A any] struct {
		name string
		args args[A]
		want bool
	}
	tests := []testCase[string]{
		{
			name: "check if all words start with a capital letter",
			args: args[string]{
				as: []string{"Apple", "Pear", "Banna"},
				predicate: func(next string) bool {
					return len(next) > 0 && unicode.IsUpper([]rune(next)[0])
				},
			},
			want: true,
		},
		{
			name: "empty string should fail, check for all none empty",
			args: args[string]{
				as: []string{"", "none-empty"},
				predicate: func(next string) bool {
					return len(next) > 0
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, ForAll(tt.args.as, tt.args.predicate), "ForAll(%v, %v)", tt.args.as, tt.args.predicate)
		})
	}
}

func TestReduce(t *testing.T) {
	type args[A any] struct {
		as     []A
		reduce func(prev, next A) A
	}
	type testCase[A any] struct {
		name string
		args args[A]
		want A
	}
	tests := []testCase[int]{
		{
			name: "sum of nil",
			args: args[int]{
				as: nil,
				reduce: func(prev, next int) int {
					return prev + next
				},
			},
			want: 0,
		},
		{
			name: "sum of one number",
			args: args[int]{
				as: []int{1},
				reduce: func(prev, next int) int {
					return prev + next
				},
			},
			want: 1,
		},
		{
			name: "sum of list of numbers",
			args: args[int]{
				as: []int{1, 2, 3, 4},
				reduce: func(prev, next int) int {
					return prev + next
				},
			},
			want: 10,
		},

		{
			name: "successive quotient of numbers",
			args: args[int]{
				as: []int{10, 2, 5},
				reduce: func(prev, next int) int {
					return prev / next
				},
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, Reduce(tt.args.as, tt.args.reduce), "Reduce(%v, %v)", tt.args.as, tt.args.reduce)
		})
	}
}

func TestPipe(t *testing.T) {
	type args[A any, B any, C any] struct {
		f func(A) B
		g func(B) C
	}
	type testCase[A any, B any, C any] struct {
		name string
		args args[A, B, C]
		want func(A) C
	}
	tests := []testCase[int, int, string]{
		{
			name: "",
			args: args[int, int, string]{
				f: func(i int) int {
					return i + 10
				},
				g: strconv.Itoa,
			},
			want: func(i int) string {
				return strconv.Itoa(i + 10)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want(10), Pipe(tt.args.f, tt.args.g)(10), "Pipe(%v, %v)", tt.args.f, tt.args.g)
		})
	}
}
