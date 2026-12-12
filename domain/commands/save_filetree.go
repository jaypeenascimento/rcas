package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path"

	"github.com/jaypeenascimento/rcas/domain/entities"
)

const JSONTableName = "table.json"

func SaveFileTree(ft entities.Node, outputDir string) error {
	file, err := os.Create(path.Join(outputDir, JSONTableName))
	if err != nil {
		return fmt.Errorf("failed opening table file: %w", err)
	}

	enc := json.NewEncoder(file)

	err = enc.Encode(ft)
	if err != nil {
		return fmt.Errorf("failed writing data to file: %w", err)
	}

	return nil
}
