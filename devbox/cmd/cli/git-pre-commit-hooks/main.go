package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/infrastructures/git"
	"github.com/landmaster135/devbox/internal/git_pre_commit_hooks/usecases"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	flags := flag.NewFlagSet("git-pre-commit-hooks", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	verbose := flags.Bool("verbose", false, "show checked files")
	version := flags.Bool("version", false, "show version")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments")
		return 1
	}
	if *version {
		fmt.Println("git-pre-commit-hooks v2.0.0")
		return 0
	}
	repo, err := git.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n\n🚫 FINAL RESULT: COMMIT BLOCKED\n", err)
		return 1
	}
	service := usecases.Service{Index: repo, Out: os.Stdout, Err: os.Stderr, Verbose: *verbose}
	return service.Run()
}
