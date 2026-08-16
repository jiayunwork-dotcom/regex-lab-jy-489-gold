package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"regex-lab/internal/explain"
	"regex-lab/internal/match"
	"regex-lab/internal/reparse"
)

const usageText = `usage: regex-lab <command> [args]

commands:
  explain <pattern>               parse the pattern and print a human-readable explanation
  tokens  <pattern>               print the token stream produced by the tokenizer
  test    <pattern> -file <path>  run the pattern against each line of a file
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usageText)
		return 2
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "explain":
		return runExplain(rest)
	case "tokens":
		return runTokens(rest)
	case "test":
		return runTest(rest)
	default:
		fmt.Fprintf(os.Stderr, "regex-lab: unknown command %q\n\n%s", cmd, usageText)
		return 2
	}
}

func runExplain(args []string) int {
	if len(args) != 1 {
		fmt.Fprint(os.Stderr, usageText)
		return 2
	}
	root, _, err := reparse.Parse(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "regex-lab: %v\n", err)
		return 1
	}
	for _, line := range explain.Explain(root) {
		fmt.Println(line)
	}
	return 0
}

func runTokens(args []string) int {
	if len(args) != 1 {
		fmt.Fprint(os.Stderr, usageText)
		return 2
	}
	toks, err := reparse.Tokenize(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "regex-lab: %v\n", err)
		return 1
	}
	for _, t := range toks {
		fmt.Printf("%3d  %s\n", t.Pos, t)
	}
	return 0
}

// runTest handles "test <pattern> -file <path>". Because the pattern is a
// positional argument that may itself start with '-', flags are collected
// and reordered in front before flag.Parse sees them.
func runTest(args []string) int {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	filePath := fs.String("file", "", "path to a file with one sample line per row")

	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-file" || a == "--file":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "regex-lab: -file requires a value")
				return 2
			}
			flags = append(flags, "-file", args[i+1])
			i++
		case strings.HasPrefix(a, "-file=") || strings.HasPrefix(a, "--file="):
			name := strings.TrimPrefix(strings.TrimPrefix(a, "--"), "-")
			flags = append(flags, name)
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "regex-lab: unknown flag %q\n\n%s", a, usageText)
			return 2
		default:
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if len(positional) != 1 {
		fmt.Fprint(os.Stderr, usageText)
		return 2
	}
	if *filePath == "" {
		fmt.Fprintln(os.Stderr, "regex-lab: test requires -file <path>")
		return 2
	}

	lines, err := readLines(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "regex-lab: %v\n", err)
		return 1
	}
	results, err := match.Run(positional[0], lines)
	if err != nil {
		fmt.Fprintf(os.Stderr, "regex-lab: %v\n", err)
		return 1
	}
	fmt.Println(match.Summary(results))
	return 0
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, strings.TrimSuffix(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		f.Close()
		return nil, err
	}
	f.Close()
	return lines, nil
}
