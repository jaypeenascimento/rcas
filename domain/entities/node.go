package entities

type NodeType string

const (
	DirectoryNodeType NodeType = "dir"
	BlobNodeType      NodeType = "blob"
)

type Node struct {
	Hash string
	Type NodeType
	Path string

	Children []Node
}

func (n Node) IsDir() bool {
	return n.Type == DirectoryNodeType
}
