package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/verifier"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	flags := flag.NewFlagSet("starterverify", flag.ExitOnError)
	repo := flags.String("repo", "", "clean tracked source worktree")
	candidate := flags.String("candidate", "", "reviewed candidate directory (executes code)")
	out := flags.String("report", "", "new JSON report path outside source/candidate")
	_ = flags.Parse(os.Args[1:])
	if *repo == "" || *candidate == "" || *out == "" || flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: starterverify -repo <worktree> -candidate <directory> -report <new-file>")
		os.Exit(2)
	}
	source, e1 := filepath.Abs(*repo)
	bundle, e2 := filepath.Abs(*candidate)
	report, e3 := filepath.Abs(*out)
	if e1 != nil || e2 != nil || e3 != nil {
		fmt.Fprintln(os.Stderr, "invalid paths")
		os.Exit(2)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(report))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	report = filepath.Join(parent, filepath.Base(report))
	for _, root := range []string{source, bundle} {
		resolved, e := filepath.EvalSymlinks(root)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(2)
		}
		rel, _ := filepath.Rel(resolved, report)
		if rel == "." || (!strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && rel != "..") {
			fmt.Fprintln(os.Stderr, "report must be outside source/candidate")
			os.Exit(2)
		}
	}
	file, err := os.OpenFile(report, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	result := verifier.Verify(ctx, source, bundle)
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(result)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		fmt.Fprintln(os.Stderr, "cannot write report")
		os.Exit(1)
	}
	fmt.Printf("%s: %d/%d; roles %d/%d; report %s\n", result.Status, result.Passed, result.Expected, result.RolePassed, result.RoleExpected, report)
	if result.Status != "passed" {
		fmt.Fprintln(os.Stderr, result.Error)
		os.Exit(1)
	}
}
