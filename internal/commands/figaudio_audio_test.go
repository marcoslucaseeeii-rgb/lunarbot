package commands

import (
	"math"
	"strings"
	"testing"
)

// A cadeia de áudio da figurinha com áudio precisa normalizar o volume e
// aplicar fades (sem isso o sticker estoura/abafa perto dos outros e estala
// no fim do trecho). O probe de duração alimenta a waveform do áudio.
func TestAudioStickerFilterNormalizaEFade(t *testing.T) {
	f := audioStickerFilter()
	for _, want := range []string{"loudnorm=I=-16", "TP=-1.5", "afade=t=in", "areverse"} {
		if !strings.Contains(f, want) {
			t.Errorf("audioStickerFilter() = %q, falta %q", f, want)
		}
	}
	if strings.Count(f, "areverse") < 2 {
		t.Errorf("fade-out via areverse precisa aparecer dos dois lados: %q", f)
	}
}

func TestParseFFmpegDurationSeconds(t *testing.T) {
	stderr := "Input #0, mov,mp4:\n  Duration: 00:02:13.45, start: 0.000000, bitrate: 1200 kb/s\n"
	got, ok := parseFFmpegDurationSeconds(stderr)
	if !ok || math.Abs(got-133.45) > 0.01 {
		t.Errorf("parseFFmpegDurationSeconds = (%v, %v), want (133.45, true)", got, ok)
	}
	if _, ok := parseFFmpegDurationSeconds("Duration: N/A"); ok {
		t.Error("Duration N/A não devia parsear")
	}
	if _, ok := parseFFmpegDurationSeconds("sem duração aqui"); ok {
		t.Error("stderr sem Duration não devia parsear")
	}
}
