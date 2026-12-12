package commands

import (
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/jaypeenascimento/rcas/domain/entities"
)

func HashFiletree(node *entities.Node) ([]byte, error) {
	h := sha256.New()

	if node.IsDir() {
		for i := range node.Children {
			chash, err := HashFiletree(&node.Children[i])
			if err != nil {
				return []byte{}, err
			}

			h.Write([]byte(chash))
		}

		hash := h.Sum(nil)
		node.Hash = hash
		return h.Sum(nil), nil
	}

	f, err := os.Open(node.Path)
	if err != nil {
		return []byte{}, fmt.Errorf("error opening file %q for hashing: %w", node.Path, err)
	}

	_, err = f.WriteTo(h)
	if err != nil {
		return []byte{}, fmt.Errorf("error writing file contents of %q on hasher: %w", node.Path, err)
	}

	hash := h.Sum(nil)
	node.Hash = hash
	return hash, nil
}
