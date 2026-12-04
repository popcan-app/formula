package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/popcan-app/formula"
	"github.com/popcan-app/formula/internal/check"
	"github.com/popcan-app/formula/internal/install"
)

var errFailed = errors.New("failed")

func main() {
	cmd := newRoot(os.Stdout, os.Stderr)
	if err := cmd.Execute(); err != nil {
		if !errors.Is(err, errFailed) {
			fmt.Fprintln(os.Stderr, "formula:", err)
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func newRoot(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "formula",
		Short:         "The rules every popcan-app repository follows, and their checks",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(checkCmd(stdout), syncCmd(stdout), reportCmd(stdout), rulesCmd(stdout))
	return root
}

func formatFlag(cmd *cobra.Command, format *string) {
	cmd.Flags().StringVar(format, "format", "text", "output format: text or json")
}

func validFormat(f string) error {
	if f != "text" && f != "json" {
		return fmt.Errorf("--format must be text or json, not %q", f)
	}
	return nil
}

func pathArg(args []string) string {
	if len(args) == 0 {
		return "."
	}
	return args[0]
}

func checkCmd(out io.Writer) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "check [PATH]",
		Short: "Check a repository against the rules",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validFormat(format); err != nil {
				return err
			}
			a, err := formula.Assets()
			if err != nil {
				return err
			}
			rep, err := check.Run(pathArg(args), a)
			if err != nil {
				return err
			}
			if format == "json" {
				if err := writeJSON(out, rep); err != nil {
					return err
				}
			} else {
				writeReport(out, rep)
			}
			if rep.Errors > 0 {
				return errFailed
			}
			return nil
		},
	}
	formatFlag(cmd, &format)
	return cmd
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func writeReport(out io.Writer, rep check.Report) {
	fmt.Fprintf(out, "formula check %s (%s)\n", rep.Repo, rep.Dir)
	for _, f := range rep.Findings {
		where := f.Path
		if where == "" {
			where = "(repository)"
		}
		fmt.Fprintf(out, "%-7s %s %s: %s\n", f.Severity, f.Check, where, f.Message)
		if f.Fix != "" {
			fmt.Fprintf(out, "        fix: %s\n", f.Fix)
		}
	}
	fmt.Fprintf(out, "%s, %s", plural(rep.Errors, "error"), plural(rep.Warnings, "warning"))
	if n := len(rep.Excused); n > 0 {
		fmt.Fprintf(out, " (%d excused by [[allow]])", n)
	}
	fmt.Fprintln(out)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func syncCmd(out io.Writer) *cobra.Command {
	var dry bool
	cmd := &cobra.Command{
		Use:   "sync [PATH]",
		Short: "Write docs/RULES.md and the shared scripts into a repository",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			a, err := formula.Assets()
			if err != nil {
				return err
			}
			plan, err := install.Make(pathArg(args), a)
			if err != nil {
				return err
			}
			for _, w := range plan.Writes {
				fmt.Fprintf(out, "%-9s %s\n", w.Action, w.Path)
			}
			for _, n := range plan.Notes {
				fmt.Fprintln(out, "note:", n)
			}
			if dry {
				fmt.Fprintln(out, "dry run: nothing written")
				return nil
			}
			return plan.Apply()
		},
	}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "print the plan without writing")
	return cmd
}

func reportCmd(out io.Writer) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "report WORKSPACE",
		Short: "Check every repository of a workspace and list the registry's repositories",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validFormat(format); err != nil {
				return err
			}
			a, err := formula.Assets()
			if err != nil {
				return err
			}
			w, err := check.Workspace(args[0], a)
			if err != nil {
				return err
			}
			if format == "json" {
				if err := writeJSON(out, w); err != nil {
					return err
				}
			} else {
				writeWorkspace(out, w)
			}
			if w.Failed() {
				return errFailed
			}
			return nil
		},
	}
	formatFlag(cmd, &format)
	return cmd
}

func writeWorkspace(out io.Writer, w check.WorkspaceReport) {
	fmt.Fprintf(out, "formula report %s\n", w.Dir)
	fmt.Fprintf(out, "%-16s %-12s %-6s %-12s %s\n", "REPO", "STATUS", "STACK", "STATE", "FINDINGS")
	for _, r := range w.Repos {
		findings := "-"
		if r.Report != nil {
			findings = plural(r.Errors, "error") + ", " + plural(r.Warnings, "warning")
		}
		if r.Note != "" {
			findings += " (" + r.Note + ")"
		}
		fmt.Fprintf(out, "%-16s %-12s %-6s %-12s %s\n", r.Name, r.Status, dash(r.Stack), r.State, findings)
	}
	for _, r := range w.Repos {
		if r.Report == nil || r.Errors == 0 {
			continue
		}
		fmt.Fprintln(out)
		var b strings.Builder
		writeReport(&b, *r.Report)
		fmt.Fprint(out, b.String())
	}
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func rulesCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "rules",
		Short: "Print the rules (docs/RULES.md)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := out.Write(formula.Rules)
			return err
		},
	}
}
