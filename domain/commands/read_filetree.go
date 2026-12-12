package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/jaypeenascimento/rcas/domain/entities"
)

func ReadFiletree(path string) (entities.Node, error) {
	var node entities.Node

	fi, err := os.Stat(path)
	if err != nil {
		return entities.Node{}, err
	}

	node.Path = path
	node.Type = NodeType(fi)

	if fi.IsDir() {
		c, err := os.ReadDir(path)
		if err != nil {
			return entities.Node{}, err
		}

		for _, f := range c {
			childPath := filepath.Join(path, f.Name())
			cn, err := ReadFiletree(childPath)
			if err != nil {
				return entities.Node{}, fmt.Errorf("failed reading child: %w", err)
			}

			node.Children = append(node.Children, cn)
		}

		node.Children = SortChildren(node.Children)
	}

	return node, nil
}

func SortChildren(c []entities.Node) []entities.Node {
	slices.SortFunc(c, func(a, b entities.Node) int {
		if a.Path == b.Path {
			return 0
		}

		if a.Path > b.Path {
			return 1
		} else {
			return -1
		}
	})

	return c
}

func NodeType(fi os.FileInfo) entities.NodeType {
	if fi.IsDir() {
		return entities.DirectoryNodeType
	}
	return entities.BlobNodeType
}
