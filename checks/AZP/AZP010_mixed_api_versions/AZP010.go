// Package AZP010 defines an analyzer that reports a package that uses more than one version of the same API.
package AZP010

import (
	"go/ast"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer checks the SDK packages a package imports for two versions of one API: the same call then behaves differently from one resource to
// the next, and the two sets of types need aliases to tell apart.
var Analyzer = &analysis.Analyzer{
	Name: "AZP010",
	Doc:  "check that a package uses one version of each API",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZP/AZP010_mixed_api_versions/README.md",
	Run:  run,
}

// versioned is an import path with an API version in it, which is a date: the API before it, and the version.
var versioned = regexp.MustCompile(`^(.+)/(\d{4}-\d{2}-\d{2}(?:-[a-z]+)?)(?:/|$)`)

func run(pass *analysis.Pass) (any, error) {
	// each API the package imports, and each import of it by version
	var apis []string
	byVersion := map[string]map[string][]*ast.ImportSpec{}
	for _, file := range pass.Files {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			m := versioned.FindStringSubmatch(path)
			if err != nil || len(m) != 3 {
				continue
			}

			if byVersion[m[1]] == nil {
				apis = append(apis, m[1])
				byVersion[m[1]] = map[string][]*ast.ImportSpec{}
			}

			byVersion[m[1]][m[2]] = append(byVersion[m[1]][m[2]], spec)
		}
	}

	for _, api := range apis {
		if len(byVersion[api]) < 2 {
			continue
		}

		// the version to settle on is the one most imports use, and the newest of those when it is a tie
		versions := make([]string, 0, len(byVersion[api]))
		for version := range byVersion[api] {
			versions = append(versions, version)
		}

		slices.Sort(versions)
		main := versions[0]
		for _, version := range versions {
			if len(byVersion[api][version]) >= len(byVersion[api][main]) {
				main = version
			}
		}

		// the API is named by the last part of its path, past the mgmt older SDKs end it with
		name := strings.TrimSuffix(api, "/mgmt")
		name = name[strings.LastIndex(name, "/")+1:]
		for _, version := range versions {
			if version == main {
				continue
			}

			for _, spec := range byVersion[api][version] {
				pass.Reportf(spec.Path.Pos(), "%s is used at API version %s here and %s elsewhere in this package - use one version", name, version, main)
			}
		}
	}

	return nil, nil
}
