package pipeline

import "context"


type Processor interface {
	Process(ctx context.Context, fileContent []byte, filename, contentType string) (string, error)
}