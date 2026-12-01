package components

import (
	"encoding/json"
	"strings"
	"testing"
)

const loudnessStream = `{
	"loudness": "-25.17",
	"peak": "-9.62",
	"lra": "10.80",
	"gainOffset": "0.13",
	"threshold": "-36.42",
	"gain": "-3.5",
	"albumGain": "-4.25",
	"albumPeak": "0.98",
	"albumRange": "7.1",
	"loudnessAnalysisVersion": "0.02",
	"streamIdentifier": "256"
}`

func TestStreamTakesLoudnessValuesAsStrings(t *testing.T) {
	var s Stream
	if err := json.Unmarshal([]byte(loudnessStream), &s); err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if s.GetLra() == nil || *s.GetLra() != 10.80 {
		t.Errorf("lra = %v", s.GetLra())
	}
	if s.GetAlbumGain() == nil || *s.GetAlbumGain() != -4.25 {
		t.Errorf("albumGain = %v", s.GetAlbumGain())
	}

	var d MediaContainerWithDecisionStream
	if err := json.Unmarshal([]byte(loudnessStream), &d); err != nil {
		t.Fatalf("MediaContainerWithDecisionStream: %v", err)
	}
	if d.GetLra() == nil || *d.GetLra() != 10.80 {
		t.Errorf("decision lra = %v", d.GetLra())
	}
	if d.GetStreamIdentifier() == nil || *d.GetStreamIdentifier() != 256 {
		t.Errorf("decision streamIdentifier = %v", d.GetStreamIdentifier())
	}
}

func TestADecodeErrorNamesTheFieldPath(t *testing.T) {
	data := `{"Part":[{"Stream":[{"lra":"1.5"},{"default":"yes"}]}]}`
	var m Media
	err := json.Unmarshal([]byte(data), &m)
	if err == nil {
		t.Fatal("decoded a string into a bool")
	}
	const want = "Part[0].Stream[1].default: "
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error %q, want it to start with %q", err, want)
	}
}

func TestStringFloat64TakesNumbersAndInfinity(t *testing.T) {
	for in, want := range map[string]float64{`10.8`: 10.8, `"10.8"`: 10.8, `""`: 0} {
		var f StringFloat64
		if err := json.Unmarshal([]byte(in), &f); err != nil || float64(f) != want {
			t.Errorf("%s = %v, %v", in, f, err)
		}
	}
	var f StringFloat64
	if err := json.Unmarshal([]byte(`"-inf"`), &f); err != nil || float64(f) > -1e308 {
		t.Errorf("-inf = %v, %v", f, err)
	}
}
