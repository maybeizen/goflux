// Command covercheck enforces exact 100% unit statement coverage across all
// shipped GoFlux production packages and in aggregate using integer counters.
//
// Unlike `go tool cover -func`, which rounds 99.99% to 100.0%, covercheck
// parses every coverage block, validates duplicate blocks for consistency,
// classifies packages against `go list -json ./...`, and fails closed on any
// uncovered statement, omitted production package, zero-statement project, or
// malformed profile.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"sort"
	"strconv"
	"strings"
)

// PackageInfo is the subset of `go list -json` metadata used to classify
// packages and verify that no production package is omitted from coverage.
type PackageInfo struct {
	ImportPath string   `json:"ImportPath"`
	ModulePath string   `json:"-"`
	GoFiles    []string `json:"GoFiles"`
	Module     *struct {
		Path string `json:"Path"`
	} `json:"Module"`
}

// Block represents a single merged Go coverage block.
type Block struct {
	File      string
	Range     string
	NumStmt   int
	Count     int
	ImportPkg string
}

// PackageSummary aggregates integer statement counts for one production package.
type PackageSummary struct {
	ImportPath string
	Covered    int
	Total      int
	Uncovered  []Block
}

// Report contains the complete evaluation of a coverage profile.
type Report struct {
	Mode          string
	Packages      []PackageSummary
	TotalCovered  int
	TotalStmts    int
	ExcludedPkgs  []string
	ZeroStmtPkgs  []string
	MissingPkgs   []string
	UnknownFiles  []string
	UncoveredBlks []Block
}

// IsExcludedPackage reports whether importPath is an explicitly classified
// non-production path (tools, examples, or test-only helpers).
func IsExcludedPackage(modulePath, importPath string) bool {
	if modulePath == "" {
		return false
	}
	if importPath == modulePath {
		return false
	}
	if !strings.HasPrefix(importPath, modulePath+"/") {
		return false
	}
	rel := strings.TrimPrefix(importPath, modulePath+"/")
	nonProdPrefixes := []string{
		"tools",
		"examples",
		"internal/testkit",
	}
	for _, prefix := range nonProdPrefixes {
		if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
			return true
		}
	}
	return false
}

// ParseProfile parses a Go coverprofile from r, merging duplicate blocks that
// share the same (file, range) key and failing on contradictory statement
// counts, invalid mode headers, or malformed lines.
func ParseProfile(r io.Reader) (string, []Block, error) {
	scanner := bufio.NewScanner(r)
	// Support long file paths without truncating.
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var mode string
	type blockKey struct {
		file string
		rng  string
	}
	seen := make(map[blockKey]int)
	var blocks []Block

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if mode == "" {
			if !strings.HasPrefix(line, "mode:") {
				return "", nil, fmt.Errorf("line %d: expected mode header, got %q", lineNum, line)
			}
			m := strings.TrimSpace(strings.TrimPrefix(line, "mode:"))
			if m != "set" && m != "count" && m != "atomic" {
				return "", nil, fmt.Errorf("line %d: unsupported coverage mode %q", lineNum, m)
			}
			mode = m
			continue
		}

		// Format: <file>:<startLine>.<startCol>,<endLine>.<endCol> <numStmt> <count>
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return "", nil, fmt.Errorf("line %d: malformed block %q", lineNum, line)
		}
		colonIdx := strings.LastIndex(fields[0], ":")
		if colonIdx <= 0 || colonIdx == len(fields[0])-1 {
			return "", nil, fmt.Errorf("line %d: malformed file:range %q", lineNum, fields[0])
		}
		file := fields[0][:colonIdx]
		rng := fields[0][colonIdx+1:]
		if !strings.Contains(rng, ",") || !strings.Contains(rng, ".") {
			return "", nil, fmt.Errorf("line %d: malformed range %q", lineNum, rng)
		}

		numStmt, err := strconv.Atoi(fields[1])
		if err != nil || numStmt < 0 {
			return "", nil, fmt.Errorf("line %d: invalid statement count %q", lineNum, fields[1])
		}
		count, err := strconv.Atoi(fields[2])
		if err != nil || count < 0 {
			return "", nil, fmt.Errorf("line %d: invalid execution count %q", lineNum, fields[2])
		}

		pkgPath := path.Dir(file)
		key := blockKey{file: file, rng: rng}
		if idx, ok := seen[key]; ok {
			if blocks[idx].NumStmt != numStmt {
				return "", nil, fmt.Errorf("line %d: contradictory statement count for %s:%s (%d vs %d)",
					lineNum, file, rng, blocks[idx].NumStmt, numStmt)
			}
			blocks[idx].Count += count
			continue
		}

		seen[key] = len(blocks)
		blocks = append(blocks, Block{
			File:      file,
			Range:     rng,
			NumStmt:   numStmt,
			Count:     count,
			ImportPkg: pkgPath,
		})
	}
	if err := scanner.Err(); err != nil {
		return "", nil, fmt.Errorf("read coverage profile: %w", err)
	}
	if mode == "" {
		return "", nil, errors.New("empty coverage profile: missing mode header")
	}
	return mode, blocks, nil
}

// Check evaluates parsed blocks against the discovered workspace packages and
// enforces exact 100% statement coverage (covered == total) for every
// production package and in aggregate.
func Check(modulePath, mode string, blocks []Block, pkgs []PackageInfo) (Report, error) {
	rep := Report{Mode: mode}

	prodPkgs := make(map[string]PackageInfo)
	excludedPkgs := make(map[string]struct{})
	for _, p := range pkgs {
		mp := modulePath
		if mp == "" && p.Module != nil {
			mp = p.Module.Path
		}
		if mp == "" {
			return rep, fmt.Errorf("package %q has unknown module path", p.ImportPath)
		}
		if p.ImportPath != mp && !strings.HasPrefix(p.ImportPath, mp+"/") {
			return rep, fmt.Errorf("unclassified package outside module %q: %q", mp, p.ImportPath)
		}
		if IsExcludedPackage(mp, p.ImportPath) {
			excludedPkgs[p.ImportPath] = struct{}{}
			rep.ExcludedPkgs = append(rep.ExcludedPkgs, p.ImportPath)
			continue
		}
		prodPkgs[p.ImportPath] = p
	}
	sort.Strings(rep.ExcludedPkgs)

	if len(prodPkgs) == 0 {
		return rep, errors.New("no production packages discovered")
	}

	summaries := make(map[string]*PackageSummary, len(prodPkgs))
	seenInProfile := make(map[string]bool, len(prodPkgs))
	for ip := range prodPkgs {
		summaries[ip] = &PackageSummary{ImportPath: ip}
	}

	unknownFileSet := make(map[string]struct{})
	for _, b := range blocks {
		if _, isExcl := excludedPkgs[b.ImportPkg]; isExcl {
			continue
		}
		sum, ok := summaries[b.ImportPkg]
		if !ok {
			unknownFileSet[b.File] = struct{}{}
			continue
		}
		seenInProfile[b.ImportPkg] = true
		sum.Total += b.NumStmt
		if b.Count > 0 {
			sum.Covered += b.NumStmt
		} else if b.NumStmt > 0 {
			sum.Uncovered = append(sum.Uncovered, b)
			rep.UncoveredBlks = append(rep.UncoveredBlks, b)
		}
	}

	for f := range unknownFileSet {
		rep.UnknownFiles = append(rep.UnknownFiles, f)
	}
	sort.Strings(rep.UnknownFiles)

	pkgNames := make([]string, 0, len(prodPkgs))
	for ip := range prodPkgs {
		pkgNames = append(pkgNames, ip)
	}
	sort.Strings(pkgNames)

	for _, ip := range pkgNames {
		sum := summaries[ip]
		p := prodPkgs[ip]
		if !seenInProfile[ip] && len(p.GoFiles) > 0 {
			rep.MissingPkgs = append(rep.MissingPkgs, ip)
		}
		if seenInProfile[ip] && sum.Total == 0 {
			rep.ZeroStmtPkgs = append(rep.ZeroStmtPkgs, ip)
		}
		rep.Packages = append(rep.Packages, *sum)
		rep.TotalCovered += sum.Covered
		rep.TotalStmts += sum.Total
	}

	var errs []string
	if len(rep.UnknownFiles) > 0 {
		errs = append(errs, fmt.Sprintf("unclassified files in profile: %s", strings.Join(rep.UnknownFiles, ", ")))
	}
	if len(rep.MissingPkgs) > 0 {
		errs = append(errs, fmt.Sprintf("production packages missing from coverage profile: %s", strings.Join(rep.MissingPkgs, ", ")))
	}
	if rep.TotalStmts == 0 {
		errs = append(errs, "total production statements is 0 (not valid evidence of coverage)")
	}
	if rep.TotalCovered != rep.TotalStmts || len(rep.UncoveredBlks) > 0 {
		errs = append(errs, fmt.Sprintf("incomplete coverage: %d/%d statements covered (%d uncovered blocks)",
			rep.TotalCovered, rep.TotalStmts, len(rep.UncoveredBlks)))
	}
	if len(errs) > 0 {
		return rep, errors.New(strings.Join(errs, "; "))
	}
	return rep, nil
}

// ListPackages runs `go list -json ./...` in dir and returns the decoded
// package list and module path.
func ListPackages(dir string) (string, []PackageInfo, error) {
	cmd := exec.Command("go", "list", "-json", "./...")
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("go list -json ./...: %w", err)
	}
	return DecodePackageList(bytes.NewReader(out))
}

// DecodePackageList parses a stream of JSON objects produced by `go list -json`.
func DecodePackageList(r io.Reader) (string, []PackageInfo, error) {
	dec := json.NewDecoder(r)
	var pkgs []PackageInfo
	var modulePath string
	for {
		var p PackageInfo
		if err := dec.Decode(&p); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", nil, fmt.Errorf("decode go list output: %w", err)
		}
		if p.Module != nil && p.Module.Path != "" {
			if modulePath == "" {
				modulePath = p.Module.Path
			}
			p.ModulePath = p.Module.Path
		}
		pkgs = append(pkgs, p)
	}
	return modulePath, pkgs, nil
}

// FormatReport writes a human-readable coverage summary to w.
func FormatReport(w io.Writer, rep Report) {
	_, _ = fmt.Fprintf(w, "covercheck (mode: %s)\n", rep.Mode)
	for _, p := range rep.Packages {
		if p.Total == 0 {
			_, _ = fmt.Fprintf(w, "  %-45s N/A (0 statements)\n", p.ImportPath)
			continue
		}
		status := "PASS"
		if p.Covered != p.Total {
			status = "FAIL"
		}
		_, _ = fmt.Fprintf(w, "  %-45s %d/%d statements [%s]\n", p.ImportPath, p.Covered, p.Total, status)
		for _, u := range p.Uncovered {
			_, _ = fmt.Fprintf(w, "    UNCOVERED %s:%s (%d statements, 0 hits)\n", u.File, u.Range, u.NumStmt)
		}
	}
	_, _ = fmt.Fprintf(w, "  TOTAL PRODUCTION: %d/%d statements\n", rep.TotalCovered, rep.TotalStmts)
	if len(rep.ExcludedPkgs) > 0 {
		_, _ = fmt.Fprintf(w, "  EXCLUDED NON-PRODUCTION: %s\n", strings.Join(rep.ExcludedPkgs, ", "))
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("covercheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	profilePath := fs.String("profile", "coverage.out", "path to Go coverage profile")
	dir := fs.String("dir", "", "module directory for go list (defaults to working directory)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	f, err := os.Open(*profilePath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "covercheck: open profile: %v\n", err)
		return 1
	}
	defer func() { _ = f.Close() }()

	mode, blocks, err := ParseProfile(f)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "covercheck: parse profile: %v\n", err)
		return 1
	}

	modulePath, pkgs, err := ListPackages(*dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "covercheck: list packages: %v\n", err)
		return 1
	}

	rep, checkErr := Check(modulePath, mode, blocks, pkgs)
	FormatReport(stdout, rep)
	if checkErr != nil {
		_, _ = fmt.Fprintf(stderr, "covercheck: FAILED: %v\n", checkErr)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
