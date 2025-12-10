// File: assets.go (located in your project's root directory)

package assets

import (
	"embed"
	"log"
)

//go:embed *
var Assets embed.FS

func GoEmbed(filePath string) []byte {
	fileBytes, err := Assets.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Failed to read embedded file: %v", err)
	}
	return fileBytes
}
