package wininstall

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Exercise native file identity and no-replace handling with disposable data.
// No launch, installation or changes to the process executable.
func TestNativeNoReplaceAndCleanup(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "Glidepair (1).exe")
	content := fixturePE()
	stage, err := privateStage(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	if err = stageImage(stage.File, bytes.NewReader(content), hashBytes(content)); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(name, []byte("keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = stage.move(name); err == nil {
		t.Fatal("overwrote an existing file")
	}
	if got, err := os.ReadFile(name); err != nil || string(got) != "keep me" {
		t.Fatal("changed existing file")
	}
	token := priorToken(stage.id, hashBytes(content))
	prior := filepath.Join(dir, previousPrefix(stage.id)+token+".exe")
	if err = stage.move(prior); err != nil {
		t.Fatal(err)
	}
	stage.Close()
	if !cleanPrevious(prior, priorToken(stage.id, hashBytes(nil))) {
		t.Fatal("unexpected retry")
	}
	if _, err = os.Stat(prior); err != nil {
		t.Fatal("deleted file with wrong digest")
	}
	if !cleanPrevious(prior, token) {
		t.Fatal("failed to clean verified copy")
	}
	if _, err = os.Stat(prior); !os.IsNotExist(err) {
		t.Fatal("old copy still present")
	}
}
