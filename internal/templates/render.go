package templates

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"text/template"
)

func (t Template) Render(data map[string]any) ([]byte, error) {
	for _, need := range t.Requires {
		present := data["bg"] != nil && data["fg"] != nil
		if need != "special" {
			var value any = data
			present = true
			for key := range strings.SplitSeq(need, ".") {
				values, ok := value.(map[string]any)
				if !ok {
					present = false
					break
				}
				value, ok = values[key]
				if !ok || value == nil {
					present = false
					break
				}
			}
		}
		if !present {
			return nil, fmt.Errorf("%s: missing required set %q", t.Path, need)
		}
	}
	parsed, err := template.New(t.Name).Option("missingkey=error").Funcs(template.FuncMap{"alpha": alpha}).Parse(t.body)
	if err != nil {
		return nil, fmt.Errorf("%s: parse body: %w", t.Path, err)
	}
	var out bytes.Buffer
	if err := parsed.Execute(&out, data); err != nil {
		return nil, fmt.Errorf("%s: render: %w", t.Path, err)
	}
	return out.Bytes(), nil
}

func alpha(color map[string]any, opacity float64) (string, error) {
	if math.IsNaN(opacity) || opacity < 0 || opacity > 1 {
		return "", fmt.Errorf("alpha: opacity must be between 0 and 1")
	}
	hex, ok := color["hex"].(string)
	if !ok || len(hex) != 7 {
		return "", fmt.Errorf("alpha: expected colour with #rrggbb hex")
	}
	return fmt.Sprintf("%s%02x", hex, uint8(math.Round(opacity*255))), nil
}
