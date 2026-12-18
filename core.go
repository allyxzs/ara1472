package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Observation is one visual/CCD magnitude estimate at a Julian Date.
type Observation struct {
	JD        float64 `json:"jd"`
	Magnitude float64 `json:"magnitude"`
	Note      string  `json:"note,omitempty"`
}

// Log is the input: one star, its observations and an optional known period.
type Log struct {
	Star         string        `json:"star"`
	PeriodDays   float64       `json:"period_days,omitempty"`
	Observations []Observation `json:"observations"`
}

// FoldedPoint is an observation folded on the adopted period.
type FoldedPoint struct {
	JD        float64 `json:"jd"`
	Phase     float64 `json:"phase"`
	Magnitude float64 `json:"magnitude"`
}

// Summary is the observing-log analysis. Magnitudes run backwards:
// brightest = smallest magnitude, faintest = largest.
type Summary struct {
	Star            string        `json:"star"`
	Count           int           `json:"count"`
	MeanMagnitude   float64       `json:"mean_magnitude"`
	Brightest       float64       `json:"brightest_magnitude"`
	Faintest        float64       `json:"faintest_magnitude"`
	Amplitude       float64       `json:"amplitude_mag"`
	StdDev          float64       `json:"stddev_mag"`
	SpanDays        float64       `json:"span_days"`
	FirstJD         float64       `json:"first_jd"`
	LastJD          float64       `json:"last_jd"`
	KnownPeriod     float64       `json:"known_period_days,omitempty"`
	EstimatedPeriod float64       `json:"estimated_period_days,omitempty"`
	PeriodUsed      float64       `json:"period_used_days,omitempty"`
	PeriodSource    string        `json:"period_source"` // known | estimated | none
	Classification  string        `json:"classification"`
	Observations    []Observation `json:"observations"`
	Folded          []FoldedPoint `json:"folded"`
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// ClassifyVariability buckets the peak-to-peak amplitude (magnitudes).
func ClassifyVariability(amplitude float64) string {
	switch {
	case amplitude < 0.05:
		return "stable"
	case amplitude < 0.30:
		return "low_amplitude"
	case amplitude < 1.00:
		return "moderate_amplitude"
	default:
		return "high_amplitude"
	}
}

// Phase folds a JD on a period, relative to an epoch, into [0,1).
func Phase(jd, epoch, period float64) float64 {
	p := math.Mod((jd-epoch)/period, 1.0)
	if p < 0 {
		p++
	}
	return p
}

// EstimatePeriod runs a simplified Lomb-Scargle periodogram over a
// frequency grid and returns the best period in days (0 if not feasible).
func EstimatePeriod(obs []Observation) float64 {
	if len(obs) < 6 {
		return 0
	}
	span := obs[len(obs)-1].JD - obs[0].JD
	if span <= 0 {
		return 0
	}
	mean := 0.0
	for _, o := range obs {
		mean += o.Magnitude
	}
	mean /= float64(len(obs))
	ys := make([]float64, len(obs))
	varSum := 0.0
	for i, o := range obs {
		ys[i] = o.Magnitude - mean
		varSum += ys[i] * ys[i]
	}
	if varSum == 0 {
		return 0
	}
	// Frequencies: from just under one cycle over the span up to
	// 5 cycles/day, oversampled 8x relative to 1/span.
	fMin := 0.9 / span
	fMax := 5.0
	df := 1.0 / (span * 8)
	bestF, bestPower := 0.0, -1.0
	for f := fMin; f <= fMax; f += df {
		w := 2 * math.Pi * f
		// tau makes the sine/cosine basis orthogonal (classic LS).
		var s2, c2 float64
		for _, o := range obs {
			s2 += math.Sin(2 * w * o.JD)
			c2 += math.Cos(2 * w * o.JD)
		}
		tau := math.Atan2(s2, c2) / (2 * w)
		var yc, ysSum, cc, ss float64
		for i, o := range obs {
			ph := w * (o.JD - tau)
			c, s := math.Cos(ph), math.Sin(ph)
			yc += ys[i] * c
			ysSum += ys[i] * s
			cc += c * c
			ss += s * s
		}
		power := 0.0
		if cc > 0 {
			power += yc * yc / cc
		}
		if ss > 0 {
			power += ysSum * ysSum / ss
		}
		power /= varSum
		if power > bestPower {
			bestPower, bestF = power, f
		}
	}
	if bestF == 0 {
		return 0
	}
	return round(1/bestF, 4)
}

// Analyze validates a log and computes statistics, period and phase fold.
func Analyze(log Log) (Summary, error) {
	if log.Star == "" {
		return Summary{}, errors.New("star is required")
	}
	if len(log.Observations) < 3 {
		return Summary{}, errors.New("at least 3 observations are required")
	}
	if log.PeriodDays < 0 || math.IsNaN(log.PeriodDays) || math.IsInf(log.PeriodDays, 0) {
		return Summary{}, errors.New("period_days must be positive when given")
	}
	obs := append([]Observation(nil), log.Observations...)
	for _, o := range obs {
		if o.JD <= 0 || math.IsNaN(o.JD) || math.IsInf(o.JD, 0) {
			return Summary{}, fmt.Errorf("invalid jd %v", o.JD)
		}
		if o.Magnitude < -30 || o.Magnitude > 30 || math.IsNaN(o.Magnitude) || math.IsInf(o.Magnitude, 0) {
			return Summary{}, fmt.Errorf("magnitude %v out of plausible range -30..30", o.Magnitude)
		}
	}
	sort.SliceStable(obs, func(i, j int) bool { return obs[i].JD < obs[j].JD })

	mean, brightest, faintest := 0.0, obs[0].Magnitude, obs[0].Magnitude
	for _, o := range obs {
		mean += o.Magnitude
		brightest = math.Min(brightest, o.Magnitude)
		faintest = math.Max(faintest, o.Magnitude)
	}
	mean /= float64(len(obs))
	variance := 0.0
	for _, o := range obs {
		d := o.Magnitude - mean
		variance += d * d
	}
	variance /= float64(len(obs))
	amplitude := faintest - brightest

	estimated := EstimatePeriod(obs)
	periodUsed, source := 0.0, "none"
	if log.PeriodDays > 0 {
		periodUsed, source = log.PeriodDays, "known"
	} else if estimated > 0 {
		periodUsed, source = estimated, "estimated"
	}

	folded := []FoldedPoint{}
	if periodUsed > 0 {
		for _, o := range obs {
			folded = append(folded, FoldedPoint{
				JD: o.JD, Phase: round(Phase(o.JD, obs[0].JD, periodUsed), 4), Magnitude: o.Magnitude,
			})
		}
		sort.SliceStable(folded, func(i, j int) bool { return folded[i].Phase < folded[j].Phase })
	}

	return Summary{
		Star: log.Star, Count: len(obs),
		MeanMagnitude: round(mean, 3), Brightest: brightest, Faintest: faintest,
		Amplitude: round(amplitude, 3), StdDev: round(math.Sqrt(variance), 3),
		SpanDays: round(obs[len(obs)-1].JD-obs[0].JD, 3),
		FirstJD:  obs[0].JD, LastJD: obs[len(obs)-1].JD,
		KnownPeriod: log.PeriodDays, EstimatedPeriod: estimated,
		PeriodUsed: periodUsed, PeriodSource: source,
		Classification: ClassifyVariability(amplitude),
		Observations:   obs, Folded: folded,
	}, nil
}

// DemoLog is a deterministic synthetic light curve (fictional star,
// sinusoidal magnitude, fixed epoch; reference date 2026-12-18).
func DemoLog() Log {
	const epoch = 2461000.5
	obs := make([]Observation, 0, 48)
	for i := 0; i < 48; i++ {
		dt := float64(i) * 0.37
		mag := 8.40 + 0.45*math.Sin(2*math.Pi*dt/4.2) + 0.03*math.Sin(2*math.Pi*dt/1.13+1.7)
		obs = append(obs, Observation{JD: round(epoch+dt, 3), Magnitude: round(mag, 3)})
	}
	return Log{Star: "Demo Cepheid D-1472 (fictional)", Observations: obs}
}
