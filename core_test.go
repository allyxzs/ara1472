package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoStats(t *testing.T) {
	s, err := Analyze(DemoLog())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 48 {
		t.Fatalf("count %d", s.Count)
	}
	if s.Amplitude < 0.80 || s.Amplitude > 1.00 {
		t.Fatalf("amplitude %.3f, want ~0.9", s.Amplitude)
	}
	if math.Abs(s.MeanMagnitude-8.40) > 0.05 {
		t.Fatalf("mean %.3f", s.MeanMagnitude)
	}
	if s.Brightest >= s.MeanMagnitude || s.Faintest <= s.MeanMagnitude {
		t.Fatal("brightest/faintest ordering (magnitudes run backwards)")
	}
	if s.Classification != "moderate_amplitude" {
		t.Fatalf("classification %s", s.Classification)
	}
}

func TestPeriodRecovery(t *testing.T) {
	s, err := Analyze(DemoLog()) // synthetic period is 4.2 d, none given
	if err != nil {
		t.Fatal(err)
	}
	if s.PeriodSource != "estimated" {
		t.Fatalf("source %s", s.PeriodSource)
	}
	if math.Abs(s.EstimatedPeriod-4.2) > 0.15 {
		t.Fatalf("estimated period %.4f, want ~4.2", s.EstimatedPeriod)
	}
	if len(s.Folded) != s.Count {
		t.Fatal("folded length")
	}
	for _, f := range s.Folded {
		if f.Phase < 0 || f.Phase >= 1 {
			t.Fatalf("phase out of [0,1): %v", f.Phase)
		}
	}
}

func TestKnownPeriodWins(t *testing.T) {
	log := DemoLog()
	log.PeriodDays = 5.366
	s, err := Analyze(log)
	if err != nil {
		t.Fatal(err)
	}
	if s.PeriodSource != "known" || s.PeriodUsed != 5.366 {
		t.Fatalf("known period not used: %+v", s)
	}
	if s.EstimatedPeriod == 0 {
		t.Fatal("estimate should still be reported")
	}
}

func TestPhaseFolding(t *testing.T) {
	if got := Phase(100.0, 100.0, 4.0); got != 0 {
		t.Fatalf("epoch phase %v", got)
	}
	if got := Phase(101.0, 100.0, 4.0); got != 0.25 {
		t.Fatalf("quarter phase %v", got)
	}
	if got := Phase(99.0, 100.0, 4.0); got != 0.75 {
		t.Fatalf("negative offset phase %v", got)
	}
}

func TestClassification(t *testing.T) {
	cases := map[float64]string{0.01: "stable", 0.2: "low_amplitude", 0.6: "moderate_amplitude", 2.5: "high_amplitude"}
	for amp, want := range cases {
		if got := ClassifyVariability(amp); got != want {
			t.Fatalf("amp %v: %s != %s", amp, got, want)
		}
	}
}

func TestValidation(t *testing.T) {
	bad := []Log{
		{Star: "", Observations: DemoLog().Observations},
		{Star: "X", Observations: DemoLog().Observations[:2]},
		{Star: "X", PeriodDays: -1, Observations: DemoLog().Observations},
		{Star: "X", Observations: []Observation{{JD: 0, Magnitude: 8}, {JD: 1, Magnitude: 8}, {JD: 2, Magnitude: 8}}},
		{Star: "X", Observations: []Observation{{JD: 1, Magnitude: 99}, {JD: 2, Magnitude: 8}, {JD: 3, Magnitude: 8}}},
	}
	for i, log := range bad {
		if _, err := Analyze(log); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestSortingAndChart(t *testing.T) {
	log := Log{Star: "X", Observations: []Observation{
		{JD: 2461002.5, Magnitude: 9}, {JD: 2461000.5, Magnitude: 8}, {JD: 2461001.5, Magnitude: 8.5},
	}}
	s, err := Analyze(log)
	if err != nil {
		t.Fatal(err)
	}
	if s.Observations[0].JD != 2461000.5 || s.SpanDays != 2 {
		t.Fatalf("not sorted: %+v", s.Observations)
	}
	svg := ChartSVG(s)
	if !strings.Contains(svg, "ARA 1472") || !strings.Contains(svg, "#fde68a") || !strings.Contains(svg, "<polyline") {
		t.Fatal("chart missing expected content")
	}
	if ChartSVG(s) != svg {
		t.Fatal("chart not deterministic")
	}
}

func TestDemoDeterministic(t *testing.T) {
	a, b := DemoLog(), DemoLog()
	if len(a.Observations) != len(b.Observations) || a.Observations[10] != b.Observations[10] {
		t.Fatal("demo not deterministic")
	}
}
