// Command okf-recall points a coding agent to relevant knowledge files.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/lmapii/okf-recall/internal/claudecode"
	"github.com/lmapii/okf-recall/internal/copilot"
	"github.com/lmapii/okf-recall/internal/recall"
)

const usage = `Usage:
  okf-recall match [--docs DIR] [--prompt TEXT] [--file PATH] [--root DIR] [--max N] [--session ID]
  okf-recall hook claude-code [--docs DIR] [--root DIR] [--max N]
  okf-recall hook copilot [--docs DIR] [--root DIR] [--max N]
  okf-recall check [--docs DIR] [--root DIR] [--strict] [--ignore PATTERN]...
  okf-recall --version

Without --docs, the settings docs, max and ignore come from .okf-recall.yaml in --root.
`

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

// run never returns 2: Claude Code and Copilot can take that as a request to block.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) >= 1 && args[0] == "match" {
		if err := match(args[1:], stdout, stderr); err != nil {
			fmt.Fprintln(stderr, "okf-recall:", err)
			return 1
		}
		return 0
	}
	if len(args) >= 2 && args[0] == "hook" {
		if a, ok := adapters[args[1]]; ok {
			event, err := io.ReadAll(stdin)
			if err == nil {
				err = hook(a, args[2:], event, stdout)
			}
			if err != nil {
				a.warn(event, stdout, err)
			}
			return 0
		}
	}
	if len(args) >= 1 && args[0] == "check" {
		failed, err := check(args[1:], stdout)
		if err != nil {
			fmt.Fprintln(stderr, "okf-recall:", err)
		}
		if failed || err != nil {
			return 1
		}
		return 0
	}
	if len(args) >= 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, "okf-recall", versionOf(debug.ReadBuildInfo()))
		return 0
	}
	fmt.Fprint(stderr, usage)
	return 1
}

// versionOf returns the version Go embeds: the release tag, both in released
// builds and after go install.
func versionOf(info *debug.BuildInfo, ok bool) string {
	if !ok || info.Main.Version == "" {
		return "unknown"
	}
	return info.Main.Version
}

type options struct {
	root, docs string
	max        int
	ignore     []string
}

func maxFlag(fs *flag.FlagSet, o *options) { fs.IntVar(&o.max, "max", defaultMax, "") }

func ignoreFlag(fs *flag.FlagSet, o *options) {
	fs.Func("ignore", "", func(p string) error {
		p, err := ignorePattern(p)
		if err == nil {
			o.ignore = append(o.ignore, p)
		}
		return err
	})
}

// parse fills o from args or, without --docs, from the config file.
func parse(fs *flag.FlagSet, o *options, args []string) (err error) {
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.root, "root", ".", "")
	fs.StringVar(&o.docs, "docs", "", "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if o.root, err = filepath.Abs(o.root); err != nil {
		return err
	}

	// Values can't tell an option that was left out from one set to its default.
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["docs"] {
		if o.docs == "" {
			return errors.New("--docs is empty")
		}
		return nil
	}
	for _, name := range []string{"max", "ignore"} {
		if given[name] {
			return fmt.Errorf("--%s needs --docs; without --docs, set %s in %s", name, name, configFile)
		}
	}
	return readConfig(o)
}

func match(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("match", flag.ContinueOnError)
	prompt := fs.String("prompt", "", "")
	file := fs.String("file", "", "")
	sessionID := fs.String("session", "", "")
	var o options
	maxFlag(fs, &o)
	err := parse(fs, &o, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return nil
	}
	if err != nil {
		return err
	}
	if *prompt == "" && *file == "" {
		return errors.New("--prompt or --file is required")
	}

	var paths []string
	for _, p := range append(recall.PromptPaths(*prompt), *file) {
		if rel, ok := recall.RelPath(o.root, o.root, p); ok {
			paths = append(paths, rel)
		}
	}
	session, err := recall.OpenSession(*sessionID)
	if err != nil {
		fmt.Fprintln(stderr, "okf-recall: can't remember what was listed:", err)
	}
	files, warnings := recall.Load(o.root, o.docs)
	for _, w := range session.NewWarnings(warnings) {
		fmt.Fprintln(stderr, "okf-recall:", w)
	}
	files = session.NewFiles("", recall.Match(files, *prompt, paths))
	_, err = io.WriteString(stdout, recall.Format(files, o.max))
	return err
}

// adapter translates the hook events of one agent.
type adapter struct {
	run  func(event []byte, out io.Writer, p recall.Project) error
	warn func(event []byte, out io.Writer, err error)
}

var adapters = map[string]adapter{
	"claude-code": {
		run: func(event []byte, out io.Writer, p recall.Project) error {
			return claudecode.Run(bytes.NewReader(event), out, p.Root, p.Docs, p.Max)
		},
		warn: func(_ []byte, out io.Writer, err error) { claudecode.Warn(out, err) },
	},
	"copilot": {copilot.Run, copilot.Warn},
}

func hook(a adapter, args []string, event []byte, stdout io.Writer) (err error) {
	// An unhandled panic would exit with 2.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("internal error: %v", r)
		}
	}()
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	var o options
	maxFlag(fs, &o)
	if err := parse(fs, &o, args); err != nil {
		return err
	}
	return a.run(event, stdout, recall.Project{Root: o.root, Docs: o.docs, Max: o.max})
}
