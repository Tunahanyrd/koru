package frontend

import (
	"errors"
	"fmt"
	"strings"
)

var ErrEmptyCommand = errors.New("empty command")

type parsedCommand struct {
	Name string
	Args []string
}

type commandSpec struct {
	Name        string
	Usage       string
	Description string
}

func commandRegistry() []commandSpec {
	return []commandSpec{
		{Name: "import", Usage: "import [path]", Description: "Import a document path or open the native import dialog."},
		{Name: "search", Usage: "search <query>", Description: "Filter visible documents by text."},
		{Name: "tag", Usage: "tag <name>", Description: "Add a tag to the selected document."},
		{Name: "open", Usage: "open", Description: "Export the selected document to a temporary file and open it."},
		{Name: "export", Usage: "export [dir]", Description: "Export the selected document."},
		{Name: "delete", Usage: "delete", Description: "Soft-delete the selected document after confirmation."},
		{Name: "backup", Usage: "backup", Description: "Create a timestamped archive backup."},
		{Name: "restore", Usage: "restore <backup> <dir>", Description: "Restore a backup into a target folder."},
		{Name: "move-data", Usage: "move-data <dir>", Description: "Move the workspace data directory after confirmation."},
		{Name: "doctor", Usage: "doctor", Description: "Run a quick workspace health scan."},
		{Name: "layout", Usage: "layout free|auto|cluster|radial|inbox", Description: "Switch the board layout mode."},
		{Name: "filter", Usage: "filter tag <tag>", Description: "Show documents with the selected tag."},
		{Name: "clear", Usage: "clear", Description: "Reset search, tag filter, edge mode, and layout."},
		{Name: "help", Usage: "help", Description: "Show command help."},
		{Name: "quit", Usage: "quit", Description: "Close the Gio window."},
	}
}

func commandHelpLines() []string {
	specs := commandRegistry()
	lines := make([]string, 0, len(specs))
	for _, spec := range specs {
		lines = append(lines, fmt.Sprintf("%-28s %s", spec.Usage, spec.Description))
	}
	return lines
}

func parseCommandLine(input string) (parsedCommand, error) {
	tokens, err := splitCommandLine(strings.TrimSpace(input))
	if err != nil {
		return parsedCommand{}, err
	}
	if len(tokens) == 0 {
		return parsedCommand{}, ErrEmptyCommand
	}
	return parsedCommand{
		Name: strings.ToLower(tokens[0]),
		Args: tokens[1:],
	}, nil
}

func splitCommandLine(input string) ([]string, error) {
	var (
		tokens []string
		buf    strings.Builder
		quote  rune
		escape bool
	)

	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, buf.String())
			buf.Reset()
		}
	}

	for _, r := range input {
		switch {
		case escape:
			buf.WriteRune(r)
			escape = false
		case r == '\\':
			escape = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				buf.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
		case r == ' ' || r == '\t' || r == '\n':
			flush()
		default:
			buf.WriteRune(r)
		}
	}
	if escape {
		buf.WriteRune('\\')
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote")
	}
	flush()
	return tokens, nil
}

func joinedArgs(args []string) string {
	return strings.TrimSpace(strings.Join(args, " "))
}
