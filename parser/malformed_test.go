package parser

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestMalformed checks that malformed SQL is reported as an error. Each query
// once looped forever or panicked.
func TestMalformed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		want  string
	}{
		{"cursor option", "DECLARE c SCROLL foo CURSOR FOR SELECT 1", `unexpected token "foo"`},
		{"cursor option after CURSOR", "DECLARE c CURSOR foo FOR SELECT 1", `unexpected token "foo"`},
		{"view columns", "CREATE VIEW v (a, 1) AS SELECT 1", `unexpected token "1"`},
		{"statistics columns", "CREATE STATISTICS s ON t (a, 1)", `unexpected token "1"`},
		{"statistics columns nested", "CREATE STATISTICS s ON t ((a))", `unexpected token "("`},
		{"optimize for", "SELECT 1 OPTION (OPTIMIZE FOR (1))", `unexpected token "1"`},
		{"bounding box", "CREATE SPATIAL INDEX i ON t (c) WITH (BOUNDING_BOX = (0, ;))", `unexpected token ";"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() {
				_, err := Parse(context.Background(), strings.NewReader(tc.query))
				done <- err
			}()
			select {
			case err := <-done:
				if err == nil {
					t.Fatalf("no error for %s", tc.query)
				}
				if !strings.Contains(err.Error(), tc.want) {
					t.Errorf("got error %q, want it to contain %q", err, tc.want)
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("timed out parsing %s", tc.query)
			}
		})
	}
}
