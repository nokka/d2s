package d2s

import (
	"bytes"
	"encoding/binary"
	"log"
	"os"
	"testing"
)

/**
* Parse NokkaSorc.d2s from examples and verify the chars name
**/
func TestParse(t *testing.T) {
	path := "examples/nokkasorc"
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("Error while opening .d2s file", err)
	}

	defer file.Close()

	char, err := Parse(file)
	if err != nil {
		log.Fatal(err)
	}

	if char.Header.Name.String() != "NokkaSorc" {
		t.Errorf("Expected char name to be %v. Got %v", "NokkaSorc", char.Header.Name)
	}
}

func TestReanimateTargetChance(t *testing.T) {
	// Property 155, monster ID 300 (10 bits), chance 12 (7 bits), end marker.
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], 155|300<<9|12<<19|0x1ff<<26)
	attrs, err := parseMagicalList(&bitReader{r: bytes.NewReader(data[:])})
	if err != nil {
		t.Fatal(err)
	}
	if len(attrs) != 1 {
		t.Fatalf("got %d attributes, want 1", len(attrs))
	}
	attr := attrs[0]
	if len(attr.Values) != 2 || attr.Values[0] != 300 || attr.Values[1] != 12 {
		t.Fatalf("got values %v, want [300 12]", attr.Values)
	}
	if want := "{1}% Chance to Reanimate Target"; attr.Name != want {
		t.Errorf("got %q, want %q", attr.Name, want)
	}
}
