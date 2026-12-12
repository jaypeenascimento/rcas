package entities

import (
	"path/filepath"
	"testing"
)

func TestIteration(t *testing.T) {
	t.Run("should iterate entire tree without panic", func(t *testing.T) {
		n := fixtureTree("base/")
		for nn := range n.PostOrderNodes() {
			t.Logf("%s\n", nn.Path)
		}
	})

	t.Run("should iterate tree partially without panic", func(t *testing.T) {
		n := fixtureTree("base/")
		i := 0
		for nn := range n.PostOrderNodes() {
			t.Logf("%s\n", nn.Path)
			i++
			if i > 5 {
				break
			}
		}
	})
}

func fixtureTree(path string) Node {
	return Node{
		Path: path,
		Type: DirectoryNodeType,
		Children: []Node{
			{
				Path: filepath.Join(path, "bar.txt"),
				Type: BlobNodeType,
			},
			{
				Path: filepath.Join(path, "empty.txt"),
				Type: BlobNodeType,
			},
			{
				Path: filepath.Join(path, "prefolder"),
				Type: DirectoryNodeType,
				Children: []Node{
					{
						Path: filepath.Join(path, "prefolder", "lesgoo1"),
						Type: BlobNodeType,
					},
					{
						Path: filepath.Join(path, "prefolder", "lesgoo2"),
						Type: BlobNodeType,
					},
					{
						Path: filepath.Join(path, "prefolder", "lesgoo3"),
						Type: BlobNodeType,
					},
					{
						Path: filepath.Join(path, "subdirdasubdir"),
						Type: DirectoryNodeType,
						Children: []Node{
							{
								Path: filepath.Join(path, "subdirdasubdir", "sub_test.txt"),
								Type: BlobNodeType,
							},
						},
					},
				},
			},
			{
				Path: filepath.Join(path, "foo.txt"),
				Type: BlobNodeType,
			},
			{
				Path: filepath.Join(path, "test.txt"),
				Type: BlobNodeType,
			},
			{
				Path: filepath.Join(path, "subdir"),
				Type: DirectoryNodeType,
				Children: []Node{
					{
						Path: filepath.Join(path, "subdir", "sub_test.txt"),
						Type: BlobNodeType,
					},
				},
			},
		},
	}
}
