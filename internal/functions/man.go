package functions

import (
	"fmt"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/man"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const manUsage = `Usage: qianliyan man [page]

Read the embedded manual pages.

Pages:
  globe, demo, layers, feeds, news, brief, watch, cache, theme, keys, install

Examples:
  qianliyan man
  qianliyan man globe
  qianliyan man keys`

// Man implements `qianliyan man`.
func Man(args []string) error {
	if len(args) == 0 {
		utilities.Heading("MANUAL", fmt.Sprintf("%d embedded pages", len(man.Index())))
		rows := make([][]string, 0, len(man.Index()))
		for _, page := range man.Index() {
			rows = append(rows, []string{page.Name, page.Summary})
		}
		utilities.ColoredTable("", []string{"PAGE", "SUMMARY"},
			[]func(string) string{utilities.Cyan, utilities.Dim}, rows)
		utilities.Println()
		utilities.Printf("  %s\n", utilities.Dim("Read one:  qianliyan man globe"))
		return nil
	}

	switch args[0] {
	case "-h", "--help":
		printUsage(manUsage)
		return nil
	}
	if len(args) > 1 {
		return fmt.Errorf("man takes a single page name")
	}

	page := strings.ToLower(args[0])
	body, err := man.Read(page)
	if err != nil {
		names := make([]string, 0)
		for _, entry := range man.Index() {
			names = append(names, entry.Name)
		}
		return fmt.Errorf("no manual page %q (available: %s)", page, strings.Join(names, ", "))
	}
	utilities.Print(body)
	return nil
}
