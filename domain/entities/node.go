package entities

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
