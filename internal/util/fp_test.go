package util

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

func TestFoldLeft(t *testing.T) {
	type args[A any, B any] struct {
		as  []A
		acc B
		f   func(next A, acc B) B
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
				f: func(next string, acc string) string {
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
				f: func(next string, acc string) string {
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
