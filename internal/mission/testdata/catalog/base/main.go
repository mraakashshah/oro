package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
)

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	os.Exit(list(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func list(args []string, in io.Reader, out, errOut io.Writer) int {
	var data []item
	if err := json.NewDecoder(in).Decode(&data); err != nil {
		fmt.Fprintln(errOut, "invalid input")
		return 1
	}
	var rows []item
	rows = append(rows, data...)
	switch {
	case slices.Equal(args, []string{"list", "--format", "json"}):
		if err := json.NewEncoder(out).Encode(rows); err != nil {
			return 1
		}
	case slices.Equal(args, []string{"list"}):
		fmt.Fprintln(out, "ID\tNAME")
		for _, r := range rows {
			fmt.Fprintf(out, "%d\t%s\n", r.ID, r.Name)
		}
	default:
		fmt.Fprintln(errOut, "unknown format")
		return 2
	}
	return 0
}
