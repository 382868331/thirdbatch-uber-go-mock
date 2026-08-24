package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock005SourceContract(t *testing.T) {
    source, err := os.ReadFile("matchers.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return extraInGiven == 0 && missingFromWanted == 0") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return extraInGiven == 0 || missingFromWanted == 0") {
        t.Fatalf("mutated source contract is still present")
    }
}
