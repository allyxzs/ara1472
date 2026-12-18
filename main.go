package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1472 — Variable Star Observer (demo, 2026-12-18)",
		"pt": "ARA 1472 — Observador de Estrelas Variáveis (demo, 2026-12-18)",
		"es": "ARA 1472 — Observador de Estrellas Variables (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("%s · %d observations over %.2f d (JD %.3f .. %.3f)\n",
		s.Star, s.Count, s.SpanDays, s.FirstJD, s.LastJD)
	fmt.Printf("mean %.3f mag · brightest %.3f · faintest %.3f · amplitude %.3f mag · stddev %.3f\n",
		s.MeanMagnitude, s.Brightest, s.Faintest, s.Amplitude, s.StdDev)
	if s.PeriodUsed > 0 {
		fmt.Printf("period %.4f d (%s) · estimated %.4f d · classification %s\n",
			s.PeriodUsed, s.PeriodSource, s.EstimatedPeriod, s.Classification)
	} else {
		fmt.Printf("no period estimated · classification %s\n", s.Classification)
	}
	for i, f := range s.Folded {
		if i >= 8 {
			fmt.Printf("  … %d folded points total\n", len(s.Folded))
			break
		}
		fmt.Printf("  phase %.4f  %.3f mag  (JD %.3f)\n", f.Phase, f.Magnitude, f.JD)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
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
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1472 1.0.0")
	case "demo":
		s, err := Analyze(DemoLog())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "observe", "observar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1472 observe exemplo/observacoes.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var log Log
		if err := json.Unmarshal(raw, &log); err != nil {
			fail(err)
		}
		s, err := Analyze(log)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Analyze(DemoLog())
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | observe <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
