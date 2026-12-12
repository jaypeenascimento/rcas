package entities

import "iter"

type NodeType string

const (
	DirectoryNodeType NodeType = "dir"
	BlobNodeType      NodeType = "blob"
)

type Node struct {
	Hash []byte   `json:"hash"`
	Type NodeType `json:"type"`
	Path string   `json:"path"`

	Children []Node `json:"children,omitempty"`
}

func (n Node) IsDir() bool {
	return n.Type == DirectoryNodeType
}

// TODO: Criar funcao que retorne iter.Seq[V] para poder iterar em todos valores da arvore
// com um unico "for .. range"

func (n Node) Nodes() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		// Yields the node entered.
		if !yield(n) {
			return
		}

		// End sequence if not directory.
		// (No more to iterate on)
		if n.Type != DirectoryNodeType {
			return
		}

		for _, nChild := range n.Children {
			for nn := range nChild.Nodes() {
				if !yield(nn) {
					return
				}
			}
		}
	}
}
