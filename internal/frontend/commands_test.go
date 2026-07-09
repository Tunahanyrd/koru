package frontend

import (
	"errors"
	"testing"
)

func TestParseCommandLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want parsedCommand
	}{
		{
			name: "simple",
			in:   "layout cluster",
			want: parsedCommand{Name: "layout", Args: []string{"cluster"}},
		},
		{
			name: "quoted path",
			in:   `import "/tmp/a file.txt"`,
			want: parsedCommand{Name: "import", Args: []string{"/tmp/a file.txt"}},
		},
		{
			name: "lowercases command",
			in:   "SEARCH invoice july",
			want: parsedCommand{Name: "search", Args: []string{"invoice", "july"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCommandLine(tt.in)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got.Name != tt.want.Name || joinedArgs(got.Args) != joinedArgs(tt.want.Args) {
				t.Fatalf("parse = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseCommandLineErrors(t *testing.T) {
	if _, err := parseCommandLine("   "); !errors.Is(err, ErrEmptyCommand) {
		t.Fatalf("empty err = %v, want ErrEmptyCommand", err)
	}
	if _, err := parseCommandLine(`import "unterminated`); err == nil {
		t.Fatalf("unterminated quote returned nil error")
	}
}

func TestCommandHelpLinesGeneratedFromRegistry(t *testing.T) {
	lines := commandHelpLines()
	specs := commandRegistry()
	if len(lines) != len(specs) {
		t.Fatalf("help lines = %d, specs = %d", len(lines), len(specs))
	}
	if lines[0] == "" || specs[0].Usage == "" {
		t.Fatalf("empty help/spec line")
	}
}

func TestDialogFallbackCommands(t *testing.T) {
	tests := map[string]string{
		"importing documents":   "import ",
		"exporting document":    "export ",
		"tagging document":      "tag ",
		"restoring backup":      "restore ",
		"moving data directory": "move-data ",
	}
	for label, want := range tests {
		got, ok := fallbackCommandForAction(label)
		if !ok || got != want {
			t.Fatalf("fallbackCommandForAction(%q) = %q,%v want %q,true", label, got, ok, want)
		}
		if dialogFallbackText(label) == "" {
			t.Fatalf("dialogFallbackText(%q) is empty", label)
		}
	}
	if _, ok := fallbackCommandForAction("deleting document"); ok {
		t.Fatalf("delete should not have a command fallback without confirmation")
	}
	if !dialogCanUseCommandFallback(ErrDialogUnavailable) {
		t.Fatalf("dialog unavailable should offer command fallback")
	}
	if dialogCanUseCommandFallback(ErrDialogCanceled) {
		t.Fatalf("dialog canceled should not offer command fallback")
	}
}
