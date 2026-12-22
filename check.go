package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/lmapii/okf-recall/internal/recall"
)

// check prints problems with the knowledge files. failed is true if there are
// errors or, with --strict, any findings.
func check(args []string, stdout io.Writer) (failed bool, err error) {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	strict := fs.Bool("strict", false, "")
	var ignore []string
	fs.Func("ignore", "", func(p string) error {
		if strings.HasPrefix(p, "/") {
			return errors.New("path patterns start at --root, without a leading /")
		}
		// Common spellings of a folder that would never match.
		p = strings.TrimRight(strings.TrimPrefix(p, "./"), "/")
		if p == "" || !doublestar.ValidatePattern(p) {
			return errors.New("invalid path pattern")
		}
		ignore = append(ignore, p)
		return nil
	})
	o, err := parse(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return false, nil
	}
	if err != nil {
		return false, err
	}

	format := plain
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		workspace := os.Getenv("GITHUB_WORKSPACE")
		format = func(f recall.Finding) string { return annotation(f, workspace, o.root) }
	}
	for _, f := range recall.Check(o.root, o.docs, ignore) {
		failed = failed || f.Error || *strict
		if _, err := fmt.Fprintln(stdout, format(f)); err != nil {
			return failed, err
		}
	}
	return failed, nil
}

func level(f recall.Finding) string {
	if f.Error {
		return "error"
	}
	return "warning"
}

func plain(f recall.Finding) string {
	line := level(f) + ": " + f.Message
	if f.Path != "" {
		line = f.Path + ": " + line
	}
	return line
}

// annotation returns the workflow command that makes GitHub show f on a pull
// request. The message repeats the path, because the log leaves out the file.
// https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
func annotation(f recall.Finding, workspace, root string) string {
	command := level(f)
	if f.Path != "" {
		file := f.Path
		if workspace != "" {
			if rel, ok := recall.RelPath(workspace, root, f.Path); ok {
				file = rel
			}
		}
		command += " file=" + escape(file, true)
	}
	return "::" + command + "::" + escape(f.String(), false)
}

var (
	messageEscaper  = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscaper = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

func escape(s string, property bool) string {
	if property {
		return propertyEscaper.Replace(s)
	}
	return messageEscaper.Replace(s)
}
