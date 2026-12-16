package mood

import (
	"math"
	"testing"
)

func pulseEnvelope(bpm float64, frames int) []float64 {
	period := 60.0 * SampleRate / (hopLength * bpm)
	env := make([]float64, frames)
	for beat := 0.0; beat*period < float64(frames); beat++ {
		env[int(math.Round(beat*period))%frames] = 1
	}
	return env
}

func TestEstimateTempoFindsPulseRate(t *testing.T) {
	for _, bpm := range []float64{80, 100, 128, 140} {
		got := estimateTempo(pulseEnvelope(bpm, 1300))
		if math.Abs(got-bpm) > 0.03*bpm {
			t.Errorf("pulse at %.0f bpm: got %.1f", bpm, got)
		}
	}
}

func TestEstimateTempoResolvesBetweenLagSteps(t *testing.T) {
	got := estimateTempo(pulseEnvelope(137, 1300))
	if math.Abs(got-137) > 1.5 {
		t.Errorf("got %.1f want ~137", got)
	}
}

func TestResolveHalfTime(t *testing.T) {
	cases := []struct {
		name          string
		tempo, energy float64
		want          float64
	}{
		{"fast and quiet is halved", 185, 0.20, 92.5},
		{"fast and loud stays", 185, 0.60, 185},
		{"at threshold energy stays", 170, 0.35, 170},
		{"very fast and mid energy is halved", 199, 0.45, 99.5},
		{"very fast at tempo threshold is halved", 185, 0.40, 92.5},
		{"just below very fast threshold stays", 184, 0.40, 184},
		{"very fast and loud stays", 199, 0.60, 199},
		{"just below tempo threshold stays", 159, 0.20, 159},
		{"at tempo threshold is halved", 160, 0.20, 80},
		{"slow and quiet stays", 90, 0.10, 90},
	}
	for _, c := range cases {
		if got := resolveHalfTime(c.tempo, c.energy); got != c.want {
			t.Errorf("%s: got %.1f want %.1f", c.name, got, c.want)
		}
	}
}
