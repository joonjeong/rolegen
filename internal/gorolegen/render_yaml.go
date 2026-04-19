package gorolegen

import (
	"strconv"
	"strings"
)

func writeYAMLLine(builder *strings.Builder, level int, text string) {
	builder.WriteString(strings.Repeat("  ", level))
	builder.WriteString(text)
	builder.WriteByte('\n')
}

func yamlScalar(value string) string {
	switch value {
	case "", "*":
		return quoteString(value)
	default:
		return value
	}
}

func quoteString(value string) string {
	return strconv.Quote(value)
}

func writeStringList(builder *strings.Builder, level int, key string, values []string) {
	if len(values) == 0 {
		writeYAMLLine(builder, level, key+": []")
		return
	}

	writeYAMLLine(builder, level, key+":")

	for _, value := range values {
		writeYAMLLine(builder, level+1, "- "+yamlScalar(value))
	}
}

func writeBlockString(builder *strings.Builder, level int, key string, value string) {
	writeYAMLLine(builder, level, key+": |-")

	for _, line := range strings.Split(value, "\n") {
		writeYAMLLine(builder, level+1, line)
	}
}
