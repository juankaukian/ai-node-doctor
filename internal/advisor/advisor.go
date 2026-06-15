package advisor

import "fmt"

func New(opts Options) (Client, error) {
	switch opts.Provider {
	case "openai", "":
		return NewOpenAI(opts), nil
	case "ollama":
		return NewOllama(opts), nil
	default:
		return nil, fmt.Errorf("unsupported advisor provider %q", opts.Provider)
	}
}
