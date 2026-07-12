package app

import (
	"reflect"
	"testing"
)

func TestWithDefaultCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "no arguments launch desktop", want: []string{"desktop"}},
		{name: "explicit command is preserved", args: []string{"version"}, want: []string{"version"}},
		{name: "explicit flags are preserved", args: []string{"desktop", "--foreground"}, want: []string{"desktop", "--foreground"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := withDefaultCommand(test.args); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("withDefaultCommand(%v) = %v, want %v", test.args, got, test.want)
			}
		})
	}
}
