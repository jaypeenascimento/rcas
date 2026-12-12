package commands

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"os"

	"github.com/jaypeenascimento/rcas/domain/entities"
)

func HashFiletree(node *entities.Node) error {
	h := sha256.New()

	for n := range node.PostOrderNodes() {
		if n.Type == entities.DirectoryNodeType {
			// Write children hashes to hasher.
			for _, c := range node.Children {
				h.Write(c.Hash)
			}
		}

		if n.Type == entities.BlobNodeType {
			err := HashFileContent(n.Path, h)
			if err != nil {
				return err
			}
		}

		n.Hash = h.Sum(nil)
	}

	return nil
}

func HashFileContent(path string, h hash.Hash) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("error opening file %q for hashing: %w", path, err)
	}

	_, err = f.WriteTo(h)
	if err != nil {
		return fmt.Errorf("error writing file contents of %q on hasher: %w", path, err)
	}

	return nil
}
