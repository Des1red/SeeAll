//go:build ignore

package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiRed   = "\033[31m"
	ansiGreen = "\033[32m"
	ansiCyan  = "\033[36m"
)

type testStep struct {
	Name    string
	Dir     string
	Command string
	Args    []string
}

type testResult struct {
	Name     string
	Duration time.Duration
	Err      error
}

var useColor = func() bool {

	info, err := os.Stdout.Stat()

	return err == nil &&
		info.Mode()&os.ModeCharDevice != 0 &&
		os.Getenv("NO_COLOR") == ""
}()

func main() {

	root, err := findProjectRoot()

	if err != nil {
		fatal(err)
	}

	if err := requireCommand("go"); err != nil {
		fatal(err)
	}

	if err := requireCommand("node"); err != nil {
		fatal(err)
	}

	serverDir := filepath.Join(root, "server")
	docsDir := filepath.Join(root, "docs")

	docsTests, err := findDocsTests(docsDir)

	if err != nil {
		fatal(err)
	}

	if len(docsTests) == 0 {
		fatal(fmt.Errorf(
			"no frontend tests found under %s",
			filepath.Join(docsDir, "tests"),
		))
	}

	steps := []testStep{
		{
			Name:    "Server tests",
			Dir:     serverDir,
			Command: "go",
			Args: []string{
				"test",
				"-count=1",
				"./...",
			},
		},
		{
			Name:    "Server race tests",
			Dir:     serverDir,
			Command: "go",
			Args: []string{
				"test",
				"-race",
				"-count=1",
				"./...",
			},
		},
		{
			Name:    "Frontend tests",
			Dir:     docsDir,
			Command: "node",
			Args: append(
				[]string{"--test"},
				docsTests...,
			),
		},
	}

	results := make(
		[]testResult,
		0,
		len(steps),
	)

	failed := false

	for i, step := range steps {

		result := runStep(
			root,
			i+1,
			len(steps),
			step,
		)

		results = append(results, result)

		if result.Err != nil {
			failed = true
		}
	}

	printSummary(results)

	if failed {
		os.Exit(1)
	}
}

func runStep(
	root string,
	index int,
	total int,
	step testStep,
) testResult {

	relativeDir, err := filepath.Rel(
		root,
		step.Dir,
	)

	if err != nil {
		relativeDir = step.Dir
	}

	fmt.Printf(
		"\n%s\n",
		style(
			ansiBold+ansiCyan,
			fmt.Sprintf(
				"[%d/%d] %s",
				index,
				total,
				step.Name,
			),
		),
	)

	fmt.Printf(
		"Directory: %s\n",
		filepath.ToSlash(relativeDir),
	)

	fmt.Printf(
		"Command:   %s %s\n\n",
		step.Command,
		strings.Join(step.Args, " "),
	)

	start := time.Now()

	command := exec.Command(
		step.Command,
		step.Args...,
	)

	command.Dir = step.Dir
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	runErr := command.Run()

	duration := time.Since(start).Round(
		time.Millisecond,
	)

	if runErr != nil {

		fmt.Printf(
			"\n%s %s failed after %s\n",
			style(ansiRed, "✗"),
			step.Name,
			duration,
		)

	} else {

		fmt.Printf(
			"\n%s %s passed in %s\n",
			style(ansiGreen, "✓"),
			step.Name,
			duration,
		)
	}

	return testResult{
		Name:     step.Name,
		Duration: duration,
		Err:      runErr,
	}
}

func printSummary(results []testResult) {

	fmt.Printf(
		"\n%s\n",
		style(
			ansiBold+ansiCyan,
			"Test summary",
		),
	)

	allPassed := true

	for _, result := range results {

		status := style(
			ansiGreen,
			"PASS",
		)

		if result.Err != nil {
			status = style(
				ansiRed,
				"FAIL",
			)

			allPassed = false
		}

		fmt.Printf(
			"%-4s  %-22s %s\n",
			status,
			result.Name,
			result.Duration,
		)
	}

	if allPassed {

		fmt.Printf(
			"\n%s\n",
			style(
				ansiBold+ansiGreen,
				"All tests passed.",
			),
		)

		return
	}

	fmt.Printf(
		"\n%s\n",
		style(
			ansiBold+ansiRed,
			"One or more test stages failed.",
		),
	)
}

func findDocsTests(
	docsDir string,
) ([]string, error) {

	testsDir := filepath.Join(
		docsDir,
		"tests",
	)

	var tests []string

	err := filepath.WalkDir(
		testsDir,
		func(
			path string,
			entry fs.DirEntry,
			walkErr error,
		) error {

			if walkErr != nil {
				return walkErr
			}

			if entry.IsDir() {
				return nil
			}

			if !strings.HasSuffix(
				entry.Name(),
				".test.mjs",
			) {
				return nil
			}

			relative, err := filepath.Rel(
				docsDir,
				path,
			)

			if err != nil {
				return err
			}

			tests = append(
				tests,
				filepath.ToSlash(relative),
			)

			return nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"find frontend tests: %w",
			err,
		)
	}

	sort.Strings(tests)

	return tests, nil
}

func findProjectRoot() (string, error) {

	current, err := os.Getwd()

	if err != nil {
		return "", err
	}

	for {

		serverModule := filepath.Join(
			current,
			"server",
			"go.mod",
		)

		docsTests := filepath.Join(
			current,
			"docs",
			"tests",
		)

		if isFile(serverModule) &&
			isDirectory(docsTests) {

			return current, nil
		}

		parent := filepath.Dir(current)

		if parent == current {
			break
		}

		current = parent
	}

	return "", fmt.Errorf(
		"SeeAll project root not found; " +
			"run this from the repository or one of its subdirectories",
	)
}

func requireCommand(name string) error {

	if _, err := exec.LookPath(name); err != nil {

		return fmt.Errorf(
			"required command %q was not found",
			name,
		)
	}

	return nil
}

func isFile(path string) bool {

	info, err := os.Stat(path)

	return err == nil &&
		info.Mode().IsRegular()
}

func isDirectory(path string) bool {

	info, err := os.Stat(path)

	return err == nil &&
		info.IsDir()
}

func style(code string, value string) string {

	if !useColor {
		return value
	}

	return code + value + ansiReset
}

func fatal(err error) {

	fmt.Fprintf(
		os.Stderr,
		"%s %v\n",
		style(ansiRed, "error:"),
		err,
	)

	os.Exit(2)
}
