package spec

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

// Every primitive contract must ship its vectors, and FS must carry them.
func TestEveryContractHasVectors(t *testing.T) {
	entries, err := os.ReadDir("primitives")
	if err != nil {
		t.Fatal(err)
	}
	contracts := 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || name == "README" {
			continue
		}
		contracts++
		if _, err := fs.Stat(FS, "primitives/"+name+".vectors.yaml"); err != nil {
			t.Errorf("contract %s has no vectors in FS: %v", name, err)
		}
	}
	if contracts == 0 {
		t.Fatal("no contracts found")
	}
}
