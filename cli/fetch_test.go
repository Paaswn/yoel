package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Paaswn/yoel/core"
)

func TestPrintFetchChanges(t *testing.T) {
	original := core.ProblemLite{ID: 42, CodeName: "arrays", PrettyName: "Array Problem",
		SourcePath: "main.cpp", DirectoryPath: "arrays", IsOnLocal: true}
	for _, tc := range []struct {
		name          string
		before, after []core.ProblemLite
		want          string
	}{
		{"empty", nil, nil, "Already up to date.\n"},
		{"unchanged local problem", []core.ProblemLite{original}, []core.ProblemLite{original}, "Already up to date.\n"},
		{"added", nil, []core.ProblemLite{original}, "+ added: arrays (42) Array Problem [score: 0%]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := printFetchChanges(&out, tc.before, tc.after); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("output = %q, want %q", got, tc.want)
			}
		})
	}
	for _, field := range []string{"score", "code name", "title", "attachment", "order"} {
		t.Run(field+" updated", func(t *testing.T) {
			updated := original
			switch field {
			case "score":
				updated.BestScore = 100
			case "code name":
				updated.CodeName = "new-arrays"
			case "title":
				updated.PrettyName = "New Array Problem"
			case "attachment":
				updated.HasAttachment = true
			case "order":
				updated.SortOrder = 1
			}
			added := core.ProblemLite{ID: 43, CodeName: "graphs"}
			var out bytes.Buffer
			if err := printFetchChanges(&out, []core.ProblemLite{original}, []core.ProblemLite{updated, added}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); !strings.HasPrefix(got, "~ updated: "+updated.CodeName) ||
				!strings.Contains(got, "\n+ added: graphs (43)") || strings.Contains(got, "Already up to date") {
				t.Fatalf("unexpected output: %q", got)
			}
		})
	}
	t.Run("writer error", func(t *testing.T) {
		for _, after := range [][]core.ProblemLite{nil, {original}} {
			if err := printFetchChanges(failingFetchWriter{}, nil, after); !errors.Is(err, errFetchWrite) {
				t.Fatalf("error = %v, want %v", err, errFetchWrite)
			}
		}
	})
}

var errFetchWrite = errors.New("write failed")

type failingFetchWriter struct{}

func (failingFetchWriter) Write([]byte) (int, error) { return 0, errFetchWrite }
