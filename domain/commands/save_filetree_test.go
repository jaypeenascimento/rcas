package commands_test

import (
	"path/filepath"
	"testing"

	"github.com/jaypeenascimento/rcas/domain/commands"
)

func TestSaveFileTree(t *testing.T) {
	path := filepath.Join("../../fixtures")
	ft := fixtureTree(path)

	err := commands.SaveFileTree(ft, ".")
	if err != nil {
		t.Errorf("want no error, got: %s", err.Error())
	}

	// N fiz assert algum, so estou garantindo que o codigo roda.
}
