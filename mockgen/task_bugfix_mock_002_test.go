package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock002SourceContract(t *testing.T) {
    source, err := os.ReadFile("mockgen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i+1 < len(argTypes) && argTypes[i] == argTypes[i+1] {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i- 1 < len(argTypes) && argTypes[i] == argTypes[i+1] {") {
        t.Fatalf("mutated source contract is still present")
    }
}
