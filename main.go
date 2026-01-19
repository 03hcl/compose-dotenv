package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/compose-spec/compose-go/v2/dotenv"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	cur := map[string]string{}
	for _, e := range os.Environ() {
		k, v, ok := strings.Cut(e, "=")
		if ok {
			cur[k] = v
		}
	}
	m, err := dotenv.GetEnvFromFile(cur, []string{os.Args[1]})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		os.Stdout.WriteString(k)
		os.Stdout.WriteString("=")
		os.Stdout.WriteString(m[k])
		os.Stdout.WriteString("\x00")
	}
}
