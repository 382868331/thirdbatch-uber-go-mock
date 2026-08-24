package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock010SourceContract(t *testing.T) {
    source, err := os.ReadFile("mockgen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if currentDir == filepath.Dir(currentDir) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if currentDir != filepath.Dir(currentDir) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
