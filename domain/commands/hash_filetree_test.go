package commands_test

import (
	"path/filepath"
	"testing"

	"github.com/jaypeenascimento/rcas/domain/commands"
)

func TestHashFiletree(t *testing.T) {
	path := filepath.Join("../../fixtures")
	tree := fixtureTree(path)

	if tree.Hash != nil {
		t.Errorf("should have no hash on test start but got %s\n", tree.Hash)
	}

	newHash, err := commands.HashFiletree(&tree)
	if err != nil {
		t.Errorf("got unexpected error: %s", err.Error())
	}

	// Assert bem ruim, acoplado a estrutura da fixture.
	if tree.Hash == nil || tree.Children[0].Hash == nil {
		t.Error("should have modified node's hash, but didn't changed\n")
	}

	t.Logf("Struct: %+v\n hash: %x", tree, newHash)
}
