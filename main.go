package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printResult(res GuideResult, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	fmt.Printf("%s: %s · %s: %d\n", t["symptoms"], strings.Join(res.Symptoms, ", "), t["duration"], res.DurationDays)
	fmt.Printf("%s: %s (%s)\n", t["urgency"], res.Urgency, t["urg_"+res.Urgency])
	fmt.Println(t["reasons"] + ":")
	for _, r := range res.Reasons {
		fmt.Println("  - " + t[r])
	}
	fmt.Println(t["next_steps"] + ":")
	for _, s := range res.NextSteps {
		fmt.Println("  - " + t[s])
	}
	names := []string{}
	for _, topic := range res.Topics {
		names = append(names, t["topic_"+topic+"_t"])
	}
	fmt.Printf("%s: %s\n", t["topics"], strings.Join(names, " · "))
	fmt.Println(t["limits"])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1136 1.0.0")
	case "demo":
		res, err := Guide(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res, lang)
	case "guide", "guia":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1136 guide exemplo/sintomas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in GuideInput
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Guide(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
