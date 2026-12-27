package GreetingsTests

import (
	Hello "HelloNameCommand/src"
	"testing"
)

func TestGreeting(t *testing.T) {

	tests := []struct {
		name       string // Name of Test
		subcommand string // Subcommand Option (i.e. --shout)
		inputName  string // Name Argument
		want       string // Require to Pass
	}{
		{
			name:       "no name",
			subcommand: "",
			inputName:  "",
			want:       "Hello, Gopher!",
		},
		{
			name:       "name provided",
			subcommand: "",
			inputName:  "mike",
			want:       "Hello, mike!",
		},
		{
			name:       "invalid argument",
			subcommand: "",
			inputName:  "--hello",
			want:       "No Valid Command Found.",
		},
		{
			name:       "name with shout",
			subcommand: "--shout",
			inputName:  "world world world",
			want:       "Hello, WORLD WORLD WORLD!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if tt.subcommand != "" {
				got = Hello.Greeting([]string{tt.subcommand, tt.inputName})
			} else {
				got = Hello.Greeting(([]string{tt.inputName}))
			}

			if got != tt.want {
				t.Errorf("Greeting(%v): Expected %s, Got %s", tt.inputName, tt.want, got)
			}
		})
	}

}
