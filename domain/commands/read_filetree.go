package commands

import (
	"fmt"
	"os"
	"path/filepath"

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

	}

	return node, nil
}

func NodeType(fi os.FileInfo) entities.NodeType {
	if fi.IsDir() {
		return entities.DirectoryNodeType
	}
	return entities.BlobNodeType
}
