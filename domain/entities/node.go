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

// PostOrderNodes iterates on a post order traversal on the tree.
// Returns the real references to the nodes, usefull on hashing.
// But be carefull to not change data thinking it's a copy.
// IT'S NOT. So, be carefull!
func (n *Node) PostOrderNodes() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		iterate(n, yield)
	}
}

func iterate(n *Node, yield func(*Node) bool) bool {
	for i := range n.Children {
		if !iterate(&n.Children[i], yield) {
			return false
		}
	}

	return yield(n)
}
