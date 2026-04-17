package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"excelversion/internal/sheet"

	"github.com/joho/godotenv"
)

const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	dim     = "\033[2m"
	fgRed   = "\033[31m"
	fgGreen = "\033[32m"
	fgCyan  = "\033[36m"
	fgGray  = "\033[90m"
	fgBlue  = "\033[94m"
	fgMag   = "\033[95m"
	fgYel   = "\033[93m"
)

var useColor = true

func c(code, s string) string {
	if !useColor {
		return s
	}
	return code + s + reset
}

func main() {
	_ = godotenv.Load()
	defaultSheetID := os.Getenv("SHEET_ID")
	defaultGID := os.Getenv("SHEET_GID")

	last := flag.Int("last", 1, "cantidad de versiones más recientes a mostrar por repo")
	sheetID := flag.String("sheet", defaultSheetID, "ID del Google Sheet")
	gid := flag.String("gid", defaultGID, "GID de la pestaña del Google Sheet (default: 'Pases')")
	noColor := flag.Bool("no-color", false, "deshabilita salida con color")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: %s [flags] <repo>...\n\nFlags:\n", os.Args[0])
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nEjemplo: %s gen4-be-reports gen4-be-promotions --last=1\n", os.Args[0])
	}
	flag.CommandLine.Parse(reorderArgs(os.Args[1:]))

	if *noColor || os.Getenv("NO_COLOR") != "" {
		useColor = false
	}

	repos := flag.Args()
	if len(repos) == 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *last < 1 {
		fmt.Fprintln(os.Stderr, "--last debe ser >= 1")
		os.Exit(2)
	}

	fmt.Printf("%s %s\n\n",
		c(bold+fgCyan, "Excel Version"),
		c(fgGray, "· fetching sheet..."),
	)

	rows, err := sheet.Fetch(*sheetID, *gid)
	if err != nil {
		fmt.Fprintln(os.Stderr, c(fgRed, "error al descargar el sheet: ")+err.Error())
		os.Exit(1)
	}

	exit := 0
	for _, repo := range repos {
		matches := sheet.RowsFor(rows, repo)
		printRepo(repo, matches, *last)
		if len(matches) == 0 {
			exit = 1
		}
	}
	os.Exit(exit)
}

func printRepo(repo string, matches []sheet.Row, last int) {
	line := strings.Repeat("━", 64)
	fmt.Println(c(fgGray, line))

	if len(matches) == 0 {
		fmt.Printf("  %s  %s\n",
			c(bold+fgCyan, repo),
			c(fgRed, "sin versiones"),
		)
		fmt.Println(c(fgGray, line))
		fmt.Println()
		return
	}

	header := fmt.Sprintf("  %s", c(bold+fgCyan, repo))
	latest := fmt.Sprintf("%s", c(bold+fgGreen, matches[0].Final))
	pad := 64 - visibleLen(header) - visibleLen(latest) - 2
	if pad < 1 {
		pad = 1
	}
	fmt.Printf("%s%s%s\n", header, strings.Repeat(" ", pad), latest)
	fmt.Println(c(fgGray, line))

	n := last
	if n > len(matches) {
		n = len(matches)
	}
	for i, r := range matches[:n] {
		if i > 0 {
			fmt.Println(c(fgGray, "  "+strings.Repeat("·", 60)))
		}
		printRow(r, i == 0)
	}
	fmt.Println()
}

func printRow(r sheet.Row, latest bool) {
	tag := ""
	if latest {
		tag = " " + c(dim+fgYel, "(latest)")
	}
	fields := []struct {
		label, value, color string
	}{
		{"Version", r.Final + tag, fgGreen},
		{"Developer", r.Developer, fgBlue},
		{"Sprint", r.Sprint, fgMag},
		{"Branch", r.Branch, fgYel},
		{"Task", r.Task, ""},
		{"Done", r.Done, fgGray},
	}
	for _, f := range fields {
		v := f.value
		if strings.TrimSpace(stripANSI(v)) == "" {
			v = c(dim, "—")
		} else if f.color != "" {
			v = c(f.color, v)
		}
		fmt.Printf("  %s  %s\n", c(bold+fgGray, padRight(f.label, 10)), v)
	}
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

// visibleLen returns the visible width of s, skipping ANSI escape sequences.
func visibleLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			continue
		}
		n++
	}
	return n
}

func stripANSI(s string) string {
	var b strings.Builder
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// reorderArgs moves flag-looking args before positional ones so users can
// write e.g. "repo1 repo2 --last=1" without the flag getting swallowed.
func reorderArgs(args []string) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			positional = append(positional, a)
			continue
		}
		flags = append(flags, a)
		if strings.Contains(a, "=") {
			continue
		}
		name := strings.TrimLeft(a, "-")
		f := flag.Lookup(name)
		if f == nil {
			continue
		}
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			flags = append(flags, args[i+1])
			i++
		}
	}
	return append(flags, positional...)
}
