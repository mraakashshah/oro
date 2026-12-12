package main

import (
	"bytes"
	"testing"
)

func TestListTable(t *testing.T) {
	var out, errOut bytes.Buffer
	code := list([]string{"list"}, bytes.NewBufferString("[]"), &out, &errOut)
	if code != 0 || out.String() != "ID\tNAME\n" || errOut.Len() != 0 {
		t.Fatalf("list returned %d %q %q", code, out.String(), errOut.String())
	}
}
