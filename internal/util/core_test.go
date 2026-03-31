package util

import (
	"errors"
	"strconv"
	"testing"
	"time"
	"unicode"

	"github.com/stretchr/testify/assert"
)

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

func TestCompose(t *testing.T) {
	type args[A any, B any, C any] struct {
		f func(B) C
		g func(A) B
	}
	type testCase[A any, B any, C any] struct {
		name string
		args args[A, B, C]
		want func(A) C
	}
	tests := []testCase[int, int, string]{
		{
			name: "adds 10 then converts to string",
			args: args[int, int, string]{
				f: strconv.Itoa,
				g: func(i int) int {
					return i + 10
				},
			},
			want: func(i int) string {
				return strconv.Itoa(i + 10)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want(10), Compose(tt.args.f, tt.args.g)(10), "Compose(%v, %v)", tt.args.f, tt.args.g)
		})
	}
}

func TestMap(t *testing.T) {
	t.Run("double ints", func(t *testing.T) {
		got := Map([]int{1, 2, 3}, func(i int) int { return i * 2 })
		assert.Equal(t, []int{2, 4, 6}, got)
	})

	t.Run("int to string", func(t *testing.T) {
		got := Map([]int{1, 2}, strconv.Itoa)
		assert.Equal(t, []string{"1", "2"}, got)
	})

	t.Run("empty slice", func(t *testing.T) {
		got := Map([]int{}, func(i int) int { return i })
		assert.Equal(t, []int{}, got)
	})
}

func TestFilter(t *testing.T) {
	t.Run("even numbers", func(t *testing.T) {
		got := Filter([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 0 })
		assert.Equal(t, []int{2, 4}, got)
	})

	t.Run("no matches", func(t *testing.T) {
		got := Filter([]int{1, 3, 5}, func(i int) bool { return i%2 == 0 })
		assert.Nil(t, got)
	})

	t.Run("all match", func(t *testing.T) {
		got := Filter([]int{2, 4}, func(i int) bool { return i%2 == 0 })
		assert.Equal(t, []int{2, 4}, got)
	})
}

func TestAnyMatch(t *testing.T) {
	t.Run("one matches", func(t *testing.T) {
		got := AnyMatch(func(i int) bool { return i > 3 }, 1, 2, 4)
		assert.True(t, got)
	})

	t.Run("none match", func(t *testing.T) {
		got := AnyMatch(func(i int) bool { return i > 10 }, 1, 2, 3)
		assert.False(t, got)
	})

	t.Run("with errors.Is", func(t *testing.T) {
		target := errors.New("target")
		other := errors.New("other")
		got := AnyMatch(func(e error) bool { return errors.Is(target, e) }, other, target)
		assert.True(t, got)
	})
}

func TestCurry(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		add := func(a, b int) int { return a + b }
		add5 := Curry(add)(5)
		assert.Equal(t, 8, add5(3))
		assert.Equal(t, 15, add5(10))
	})

	t.Run("errors.Is curried", func(t *testing.T) {
		target := errors.New("target")
		isTarget := Curry(errors.Is)(target)
		assert.True(t, isTarget(target))
		assert.False(t, isTarget(errors.New("other")))
	})
}

func TestFormatTime(t *testing.T) {
	ts := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)
	got := FormatTime(ts)
	assert.Equal(t, "20260315 14:30", got)
}
