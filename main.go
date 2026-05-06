package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mojomast/hospitiaussy/pkg/hospitia"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	case "sample":
		return cmdSample(args[1:], stdout, stderr)
	case "plan":
		return cmdPlan(args[1:], stdout, stderr)
	case "demo":
		b := hospitia.GenerateBlueprint(hospitia.SampleProfile())
		fmt.Fprint(stdout, hospitia.RenderText(b))
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `Hospitia — service blueprinting for houseguest hosting boundaries

Usage:
  hospitia sample [--output visit.json]
  hospitia plan --input visit.json [--format text|markdown|json] [--output report.md]
  hospitia demo

Examples:
  hospitia sample --output cousin.json
  hospitia plan --input cousin.json --format markdown --output HOSPITIA-CARD.md
  hospitia demo`)
}

func cmdSample(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sample", flag.ContinueOnError)
	fs.SetOutput(stderr)
	output := fs.String("output", "", "write sample JSON to path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	data, _ := json.MarshalIndent(hospitia.SampleProfile(), "", "  ")
	data = append(data, '\n')
	if *output != "" {
		if err := os.WriteFile(*output, data, 0644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote sample profile to %s\n", *output)
		return 0
	}
	stdout.Write(data)
	return 0
}

func cmdPlan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	input := fs.String("input", "", "JSON visit profile path, or - for stdin")
	format := fs.String("format", "text", "text, markdown, or json")
	output := fs.String("output", "", "optional output path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *input == "" {
		fmt.Fprintln(stderr, "--input is required")
		return 2
	}
	var data []byte
	var err error
	if *input == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*input)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	profile, err := hospitia.ParseProfile(data)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	b := hospitia.GenerateBlueprint(profile)
	var rendered string
	switch strings.ToLower(*format) {
	case "text":
		rendered = hospitia.RenderText(b)
	case "markdown", "md":
		rendered = hospitia.RenderMarkdown(b)
	case "json":
		out, err := hospitia.RenderJSON(b)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		rendered = string(out) + "\n"
	default:
		fmt.Fprintln(stderr, "--format must be text, markdown, or json")
		return 2
	}
	if *output != "" {
		if err := os.WriteFile(*output, []byte(rendered), 0644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote Hospitia blueprint to %s\n", *output)
		return 0
	}
	fmt.Fprint(stdout, rendered)
	return 0
}
