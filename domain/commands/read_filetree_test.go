package commands_test

import (
	"path/filepath"
	"testing"

	"github.com/jaypeenascimento/rcas/domain/commands"
	"github.com/jaypeenascimento/rcas/domain/entities"
)

func TestReadFileTree(t *testing.T) {
	path := filepath.Join("../../fixtures")
	got, err := commands.ReadFiletree(path)
	if err != nil {
		t.Error(err)
	}

	want := fixtureTree(path)

	if !compare(t, want, got) {
		t.Errorf("wanted %v, got %v", want, got)
	}
}

func compare(t testing.TB, a, b entities.Node) bool {
	t.Helper()

	if a.Path != b.Path || a.Type != b.Type || string(a.Hash) != string(b.Hash) {
		t.Logf("failed comparing: %s to %s", a.Path, b.Path)
		return false
	}

	// Confirmed equal if is a file!
	if a.Type == entities.BlobNodeType {
		t.Logf("Sucessfull compared %s to %s", a.Path, b.Path)
		return true
	}

	// Now, directory treatment.
	if len(a.Children) != len(b.Children) {
		t.Errorf("failed comparing: %s to %s", a.Path, b.Path)
		return false
	}

	for _, ac := range a.Children {
		if !searchIn(t, ac, b.Children) {
			t.Errorf("failed finding %v on %v", ac, b.Children)
			return false
		}
	}

	t.Logf("Sucessfull compared %s to %s", a.Path, b.Path)
	return true
}

func searchIn(t testing.TB, target entities.Node, l []entities.Node) bool {
	t.Helper()

	for _, bc := range l {
		if compare(t, target, bc) {
			return true
		}
	}

	return false
}

func fixtureTree(path string) entities.Node {
	return entities.Node{
		Path: path,
		Type: entities.DirectoryNodeType,
		Children: []entities.Node{
			{
				Path: filepath.Join(path, "bar.txt"),
				Type: entities.BlobNodeType,
			},
			{
				Path: filepath.Join(path, "empty.txt"),
				Type: entities.BlobNodeType,
			},
			{
				Path: filepath.Join(path, "foo.txt"),
				Type: entities.BlobNodeType,
			},
			{
				Path: filepath.Join(path, "test.txt"),
				Type: entities.BlobNodeType,
			},
			{
				Path: filepath.Join(path, "subdir"),
				Type: entities.DirectoryNodeType,
				Children: []entities.Node{
					{
						Path: filepath.Join(path, "subdir", "sub_test.txt"),
						Type: entities.BlobNodeType,
					},
				},
			},
		},
	}
}
