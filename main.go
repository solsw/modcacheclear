package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/solsw/modhelper"
)

var (
	pattern   string
	toKeep    int
	removeAll bool
	dryRun    bool
	skipped   bool
	noOutput  bool
)

func initFlags() {
	flag.StringVar(&pattern, "regex", "", "regular expression `pattern` to match module path")
	flag.IntVar(&toKeep, "keep", 0, "number of module versions to keep")
	flag.BoolVar(&removeAll, "removeall", false, "remove all module versions")
	flag.BoolVar(&dryRun, "dryrun", false, "only print what would be deleted, without deleting anything")
	flag.BoolVar(&skipped, "printskipped", false, "print skipped module paths")
	flag.BoolVar(&noOutput, "nooutput", false, "produce no output except errors")
	flag.Parse()
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func validateFlags() {
	if toKeep < 0 {
		fatal("flag -keep must not be negative")
	}
	if removeAll && toKeep > 0 {
		fatal("flags -removeall and -keep are mutually exclusive")
	}
	if noOutput && dryRun {
		fatal("flags -nooutput and -dryrun are mutually exclusive")
	}
	if noOutput && skipped {
		fatal("flags -nooutput and -printskipped are mutually exclusive")
	}
	if removeAll && pattern == "" && !dryRun {
		fatal("-removeall without -regex would remove the entire module cache;" +
			" specify -regex, add -dryrun to preview, or use 'go clean -modcache'")
	}
}

func main() {
	initFlags()
	validateFlags()
	var w io.Writer
	if !noOutput {
		w = os.Stdout
	}
	err := modhelper.ModCacheClear(pattern, toKeep, removeAll, dryRun, skipped, w)
	if err != nil {
		fatal(err.Error())
	}
}
