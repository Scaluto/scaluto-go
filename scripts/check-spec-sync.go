//go:build ignore

// Command check-spec-sync checks whether the vendored openapi/openapi.json
// is stale relative to the Scaluto backend's own copy
// (internal/openapi/openapi_test.go in that repo enforces that *that* copy
// matches the live routes — this script only checks that our vendored copy
// matches the backend's, not that either matches production).
//
// Usage:
//
//	SCALUTO_BACKEND_OPENAPI_PATH=../scaluto/docs/openapi.json go run ./scripts/check-spec-sync.go
//
// With no path set, it just prints the vendored spec's version and a
// content hash so a maintainer can compare by hand against the backend repo.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func hash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:12]
}

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(thisFile))
	vendoredPath := filepath.Join(root, "openapi", "openapi.json")

	vendored, err := os.ReadFile(vendoredPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading %s: %v\n", vendoredPath, err)
		os.Exit(1)
	}

	var spec struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
	}
	if err := json.Unmarshal(vendored, &spec); err != nil {
		fmt.Fprintf(os.Stderr, "parsing %s: %v\n", vendoredPath, err)
		os.Exit(1)
	}

	fmt.Printf("Vendored spec: version %s, sha256:%s\n", spec.Info.Version, hash(vendored))

	backendPath := os.Getenv("SCALUTO_BACKEND_OPENAPI_PATH")
	if backendPath == "" {
		fmt.Println("Set SCALUTO_BACKEND_OPENAPI_PATH to the backend repo's docs/openapi.json to diff automatically. Skipping.")
		return
	}

	backend, err := os.ReadFile(backendPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "SCALUTO_BACKEND_OPENAPI_PATH does not exist or is unreadable: %v\n", err)
		os.Exit(1)
	}

	if hash(backend) == hash(vendored) {
		fmt.Println("In sync.")
		return
	}

	fmt.Fprintf(os.Stderr, `Out of sync with the backend OpenAPI spec.

  vendored: sha256:%s
  backend:  sha256:%s

Run:
  cp "%s" openapi/openapi.json
  go run ./scripts/generate-types.go
  git diff --stat types_generated.go

Then review the diff, update any handwritten resource code the new/changed
fields affect, and bump the module version according to semver before
tagging a release.
`, hash(vendored), hash(backend), backendPath)
	os.Exit(1)
}
