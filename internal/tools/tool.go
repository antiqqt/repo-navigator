package tools

// Tool is the injectable façade used by agents; Genkit wraps these for model tool-calls.
type Tool interface {
	Name() string
	Description() string
	Execute(input string) (output string, err error)
}
