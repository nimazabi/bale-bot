package logger

import (
	"bytes"
	"encoding/json"
)

func PrettyJSON(input string) string {
	var out bytes.Buffer
	if err := json.Indent(&out, []byte(input), "", "  "); err != nil {
		return input
	}
	return out.String()
}
