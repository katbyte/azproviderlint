// Package AZT009 defines an analyzer that reports a test naming a file that is not there.
package AZT009

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
	"github.com/katbyte/azproviderlint/lib/testdatarefs"
)

// Analyzer checks that every testdata file a test names exists, and every file its Terraform reads from any other folder. A test runs in its
// own folder, so `testdata/cert.pfx` means the file next to the test, and a test moved to another folder without its files only fails once
// it is run.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT009",
	Doc:      "check that the files a test names exist",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT009_testdata_file_missing/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// Terraform's functions that read a file, whose first argument is its path
var readsFile = map[string]bool{
	"file": true, "filebase64": true, "filebase64sha256": true, "filebase64sha512": true, "filemd5": true, "filesha1": true, "filesha256": true,
	"filesha512": true, "templatefile": true,
}

// how many folders up to look for the file a test meant
const maxUp = 6

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT009")

	for _, file := range pass.Files {
		filename := pass.Fset.Position(file.Pos()).Filename
		if !strings.HasSuffix(filename, "_test.go") {
			continue
		}

		reported := map[string]bool{}
		for _, ref := range testdatarefs.InFile(pass.Fset, file) {
			// the folder alone, a name finished at run time and the end of a longer path all say too little to look up
			if ref.Name == "" || ref.Pattern || !ref.Rooted || reported[ref.Path] {
				continue
			}

			if _, err := os.Stat(ref.Path); !os.IsNotExist(err) {
				continue
			}

			// no comment can go inside a string that runs over many lines, so one on the line the string starts counts as well
			if ignored[filename][pass.Fset.Position(ref.Lit).Line] {
				continue
			}

			reported[ref.Path] = true

			dir := filepath.Dir(filename)
			if found := nearest(dir, ref.Name); found != "" {
				pass.Reportf(ref.Pos, "%s does not exist: a test reads test data from its own folder, and the nearest copy is %s", ref.Text, found)
				continue
			}

			pass.Reportf(ref.Pos, "%s does not exist: a test reads test data from its own folder", ref.Text)
		}
	}

	// what a test's Terraform reads from a folder other than testdata, which the above has already looked at
	reported := map[string]bool{}
	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		dir := filepath.Dir(pass.Fset.Position(c.Lit.Pos()).Filename)

		// the paths that are not there, by where they are written. They are not found in the order they are written in
		missing := map[int]string{}
		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			call, ok := n.(*hclsyntax.FunctionCallExpr)
			if !ok || !readsFile[call.Name] || len(call.Args) == 0 {
				return nil
			}

			// the path as written, less the quotes and Terraform's name for the folder of the test
			at := call.Args[0].Range()
			text := c.Text(at)
			if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
				return nil
			}

			path := strings.TrimPrefix(text[1:len(text)-1], "${path.module}/")

			// a path finished at run time, one from the root or the home folder, and one the above covers
			if path == "" || strings.ContainsAny(path, "$%*~") || strings.HasPrefix(path, "/") || strings.Contains(path, "testdata") {
				return nil
			}

			if !exists(filepath.Join(dir, filepath.FromSlash(path))) {
				missing[at.Start.Byte+1] = path
			}

			return nil
		})

		// each file once, where it is first read
		for _, at := range slices.Sorted(maps.Keys(missing)) {
			full := filepath.Join(dir, filepath.FromSlash(missing[at]))
			if reported[full] {
				continue
			}

			reported[full] = true
			pass.Reportf(c.Pos(at), "%s does not exist: a test reads files from its own folder", missing[at])
		}
	}

	return nil, nil
}

// nearest returns where a testdata file of that name does exist, as a path from dir: in a folder above first, then in one beside it.
func nearest(dir, name string) string {
	up := ".."
	for range maxUp {
		if exists(filepath.Join(dir, up, "testdata", name)) {
			return filepath.ToSlash(filepath.Join(up, "testdata", name))
		}

		// the module's own folder is as far up as a test's files can be
		if exists(filepath.Join(dir, up, "go.mod")) {
			break
		}

		up = filepath.Join(up, "..")
	}

	beside, _ := filepath.Glob(filepath.Join(dir, "..", "*", "testdata", name))
	for _, path := range beside {
		if rel, err := filepath.Rel(dir, path); err == nil {
			return filepath.ToSlash(rel)
		}
	}

	return ""
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
