package lzr

import (
	"bufio"
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

type fixtureMatcher string

func (fixtureMatcher) GetData(string) []byte { return nil }
func (f fixtureMatcher) Verify(data string) string {
	if data == "fixture payload" {
		return string(f)
	}
	return ""
}

func TestMetadataOnlyRecordPreservesCandidates(t *testing.T) {
	previousSet, previousKeys, previousCounts := handshakes, handshakeKeys, fingerprintMap
	previousPriority, previousMetadataOnly := priorityFingerprintArr, *metadataOnly
	previousSummary := summaryLZR
	t.Cleanup(func() {
		handshakes, handshakeKeys, fingerprintMap = previousSet, previousKeys, previousCounts
		priorityFingerprintArr, *metadataOnly = previousPriority, previousMetadataOnly
		summaryLZR = previousSummary
	})
	handshakes, handshakeKeys, fingerprintMap = make(map[string]Handshake), nil, make(map[string]int)
	summaryLZR = &summary{}
	AddHandshake("a", fixtureMatcher("http"))
	AddHandshake("b", fixtureMatcher("ipp"))
	AddHandshake("c", fixtureMatcher("http"))
	priorityFingerprintArr = []string{"ipp"}
	*metadataOnly = true

	var buffer bytes.Buffer
	writer := &output_file{F: bufio.NewWriter(&buffer)}
	input := &packet_metadata{Data: "fixture payload"}
	writer.Record(input, nil)
	writer.Record(&packet_metadata{}, nil)
	if err := writer.F.Flush(); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(&buffer)
	for _, want := range []struct {
		selected   string
		candidates []string
		present    bool
	}{
		{"ipp", []string{"http", "ipp"}, true},
		{"unknown", []string{}, false},
	} {
		var record struct {
			Fingerprint    string
			Candidates     []string
			PayloadPresent *bool `json:"payload_present"`
			Data           *string
		}
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record.Fingerprint != want.selected || record.Candidates == nil || !slices.Equal(record.Candidates, want.candidates) ||
			record.PayloadPresent == nil || *record.PayloadPresent != want.present || record.Data != nil {
			t.Fatalf("unexpected metadata record: %+v", record)
		}
	}
	if input.Data != "fixture payload" {
		t.Fatal("metadata-only serialization mutated the input")
	}
}
