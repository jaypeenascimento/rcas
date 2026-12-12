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

func (n Node) Nodes() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		iterate(n, yield)
	}
}

func iterate(n Node, yield func(Node) bool) bool {
	if !yield(n) {
		return false
	}

	for _, nChild := range n.Children {
		if iterate(nChild, yield) {
			return false
		}
	}

	return true
}
