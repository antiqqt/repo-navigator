package llm

import (
	"encoding/json"
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"

	"github.com/antiqqt/reponavigator/internal/tools"
)

// RegisterStructuredTools mirrors our Tool implementations into Genkit tool definitions so the model only calls through Genkit.
func RegisterStructuredTools(g *genkit.Genkit, reg *tools.Registry) ([]ai.ToolRef, error) {
	order := []string{"read_file", "list_files", "apply_patch", "run_tests", "ask_human"}
	var out []ai.ToolRef

	for _, wanted := range order {
		real, ok := reg.Get(wanted)
		if !ok {
			return nil, fmt.Errorf("coder tool wiring missing tool %q", wanted)
		}
		description := real.Description()

		switch wanted {
		case "read_file":
			type input struct {
				Path string `json:"path"`
			}
			t := genkit.DefineTool(g, real.Name(), description, func(tc *ai.ToolContext, in input) (string, error) {
				payload, err := json.Marshal(in)
				if err != nil {
					return "", err
				}
				return real.Execute(string(payload))
			})
			out = append(out, t)

		case "list_files":
			type input struct {
				Subpath string `json:"subpath"`
				Limit   int    `json:"limit"`
			}
			t := genkit.DefineTool(g, real.Name(), description, func(tc *ai.ToolContext, in input) (string, error) {
				payload, err := json.Marshal(in)
				if err != nil {
					return "", err
				}
				return real.Execute(string(payload))
			})
			out = append(out, t)

		case "apply_patch":
			type input struct {
				Patch string `json:"patch"`
			}
			t := genkit.DefineTool(g, real.Name(), description, func(tc *ai.ToolContext, in input) (string, error) {
				payload, err := json.Marshal(in)
				if err != nil {
					return "", err
				}
				return real.Execute(string(payload))
			})
			out = append(out, t)

		case "run_tests":
			type input struct {
				Args []string `json:"args"`
			}
			t := genkit.DefineTool(g, real.Name(), description, func(tc *ai.ToolContext, in input) (string, error) {
				payload, err := json.Marshal(in)
				if err != nil {
					return "", err
				}
				return real.Execute(string(payload))
			})
			out = append(out, t)

		case "ask_human":
			type input struct {
				Question string `json:"question"`
			}
			t := genkit.DefineTool(g, real.Name(), description, func(tc *ai.ToolContext, in input) (string, error) {
				payload, err := json.Marshal(in)
				if err != nil {
					return "", err
				}
				return real.Execute(string(payload))
			})
			out = append(out, t)
		default:
			return nil, fmt.Errorf("unknown coder tool %s", wanted)
		}
	}

	return out, nil
}
