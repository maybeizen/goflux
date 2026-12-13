package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseProfileValidAndDuplicateMerge(t *testing.T) {
	input := strings.Join([]string{
		"mode: atomic",
		"example.com/goflux/model/snowflake.go:10.1,12.2 3 0",
		"example.com/goflux/model/snowflake.go:10.1,12.2 3 2",
		"example.com/goflux/model/snowflake.go:14.1,16.2 2 1",
	}, "\n")

	mode, blocks, err := ParseProfile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseProfile returned unexpected error: %v", err)
	}
	if mode != "atomic" {
		t.Fatalf("mode = %q, want %q", mode, "atomic")
	}
	if len(blocks) != 2 {
		t.Fatalf("len(blocks) = %d, want 2", len(blocks))
	}
	if blocks[0].Count != 2 {
		t.Fatalf("merged block count = %d, want 2", blocks[0].Count)
	}
}

func TestParseProfileErrors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "empty profile",
			input:   "   \n\n",
			wantErr: "empty coverage profile",
		},
		{
			name:    "missing mode header",
			input:   "example.com/goflux/model/a.go:1.1,2.2 1 1\n",
			wantErr: "expected mode header",
		},
		{
			name:    "invalid mode",
			input:   "mode: bogus\n",
			wantErr: "unsupported coverage mode",
		},
		{
			name:    "malformed fields",
			input:   "mode: set\nbadline\n",
			wantErr: "malformed block",
		},
		{
			name:    "missing colon in file range",
			input:   "mode: set\nno_colon 1 1\n",
			wantErr: "malformed file:range",
		},
		{
			name:    "malformed range",
			input:   "mode: set\nexample.com/goflux/model/a.go:bad 1 1\n",
			wantErr: "malformed range",
		},
		{
			name:    "negative statement count",
			input:   "mode: set\nexample.com/goflux/model/a.go:1.1,2.2 -1 1\n",
			wantErr: "invalid statement count",
		},
		{
			name:    "negative execution count",
			input:   "mode: set\nexample.com/goflux/model/a.go:1.1,2.2 1 -5\n",
			wantErr: "invalid execution count",
		},
		{
			name: "contradictory duplicate statement count",
			input: strings.Join([]string{
				"mode: atomic",
				"example.com/goflux/model/a.go:1.1,2.2 3 1",
				"example.com/goflux/model/a.go:1.1,2.2 4 1",
			}, "\n"),
			wantErr: "contradictory statement count",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := ParseProfile(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestCheckRoundingTrap9999Fails(t *testing.T) {
	// 10,000 statements covered + 1 uncovered = 99.9900% (which %.1f rounds to 100.0%).
	// Strict integer covercheck MUST fail.
	blocks := []Block{
		{File: "example.com/goflux/model/a.go", Range: "1.1,100.1", NumStmt: 10000, Count: 1, ImportPkg: "example.com/goflux/model"},
		{File: "example.com/goflux/model/a.go", Range: "101.1,102.1", NumStmt: 1, Count: 0, ImportPkg: "example.com/goflux/model"},
	}
	pkgs := []PackageInfo{
		{ImportPath: "example.com/goflux/model", GoFiles: []string{"a.go"}},
		{ImportPath: "example.com/goflux/tools/covercheck", GoFiles: []string{"main.go"}},
	}

	rep, err := Check("example.com/goflux", "atomic", blocks, pkgs)
	if err == nil {
		t.Fatal("expected Check to fail for 10000/10001 statements, got nil")
	}
	if !strings.Contains(err.Error(), "10000/10001") {
		t.Fatalf("error = %q, want 10000/10001", err.Error())
	}
	if rep.TotalCovered != 10000 || rep.TotalStmts != 10001 {
		t.Fatalf("totals = %d/%d, want 10000/10001", rep.TotalCovered, rep.TotalStmts)
	}
	if len(rep.UncoveredBlks) != 1 {
		t.Fatalf("len(UncoveredBlks) = %d, want 1", len(rep.UncoveredBlks))
	}
}

func TestCheckOmittedProductionPackageFails(t *testing.T) {
	blocks := []Block{
		{File: "example.com/goflux/model/a.go", Range: "1.1,5.1", NumStmt: 5, Count: 1, ImportPkg: "example.com/goflux/model"},
	}
	pkgs := []PackageInfo{
		{ImportPath: "example.com/goflux/model", GoFiles: []string{"a.go"}},
		{ImportPath: "example.com/goflux/rest", GoFiles: []string{"client.go"}},
	}

	_, err := Check("example.com/goflux", "atomic", blocks, pkgs)
	if err == nil {
		t.Fatal("expected Check to fail when production package is omitted from profile")
	}
	if !strings.Contains(err.Error(), "example.com/goflux/rest") {
		t.Fatalf("error = %q, want missing package name", err.Error())
	}
}

func TestCheckUnclassifiedFileAndZeroTotalFail(t *testing.T) {
	pkgs := []PackageInfo{
		{ImportPath: "example.com/goflux/model", GoFiles: []string{"a.go"}},
	}
	blocks := []Block{
		{File: "example.com/goflux/unknown/x.go", Range: "1.1,2.1", NumStmt: 1, Count: 1, ImportPkg: "example.com/goflux/unknown"},
	}
	_, err := Check("example.com/goflux", "atomic", blocks, pkgs)
	if err == nil {
		t.Fatal("expected Check to fail for unclassified file and zero total statements")
	}
	if !strings.Contains(err.Error(), "unclassified files") {
		t.Fatalf("error = %q, want unclassified files", err.Error())
	}
	if !strings.Contains(err.Error(), "total production statements is 0") {
		t.Fatalf("error = %q, want zero statements error", err.Error())
	}
}

func TestCheckFullyCoveredPasses(t *testing.T) {
	blocks := []Block{
		{File: "example.com/goflux/model/a.go", Range: "1.1,5.1", NumStmt: 5, Count: 3, ImportPkg: "example.com/goflux/model"},
		{File: "example.com/goflux/tools/covercheck/main.go", Range: "1.1,5.1", NumStmt: 10, Count: 0, ImportPkg: "example.com/goflux/tools/covercheck"},
		{File: "example.com/goflux/examples/demo/main.go", Range: "1.1,5.1", NumStmt: 8, Count: 0, ImportPkg: "example.com/goflux/examples/demo"},
		{File: "example.com/goflux/internal/testkit/fake.go", Range: "1.1,5.1", NumStmt: 4, Count: 0, ImportPkg: "example.com/goflux/internal/testkit"},
	}
	pkgs := []PackageInfo{
		{ImportPath: "example.com/goflux/model", GoFiles: []string{"a.go"}},
		{ImportPath: "example.com/goflux/tools/covercheck", GoFiles: []string{"main.go"}},
		{ImportPath: "example.com/goflux/examples/demo", GoFiles: []string{"main.go"}},
		{ImportPath: "example.com/goflux/internal/testkit", GoFiles: []string{"fake.go"}},
	}

	rep, err := Check("example.com/goflux", "atomic", blocks, pkgs)
	if err != nil {
		t.Fatalf("Check returned unexpected error: %v", err)
	}
	if rep.TotalCovered != 5 || rep.TotalStmts != 5 {
		t.Fatalf("totals = %d/%d, want 5/5", rep.TotalCovered, rep.TotalStmts)
	}
	if len(rep.ExcludedPkgs) != 3 {
		t.Fatalf("len(ExcludedPkgs) = %d, want 3", len(rep.ExcludedPkgs))
	}

	var buf bytes.Buffer
	FormatReport(&buf, rep)
	out := buf.String()
	if !strings.Contains(out, "5/5 statements [PASS]") {
		t.Fatalf("unexpected formatted report:\n%s", out)
	}
}

func TestDecodePackageList(t *testing.T) {
	raw := `{"ImportPath":"example.com/goflux/model","GoFiles":["a.go"],"Module":{"Path":"example.com/goflux"}}
{"ImportPath":"example.com/goflux/tools/covercheck","GoFiles":["main.go"],"Module":{"Path":"example.com/goflux"}}`
	mod, pkgs, err := DecodePackageList(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("DecodePackageList error: %v", err)
	}
	if mod != "example.com/goflux" {
		t.Fatalf("mod = %q, want example.com/goflux", mod)
	}
	if len(pkgs) != 2 {
		t.Fatalf("len(pkgs) = %d, want 2", len(pkgs))
	}
}
