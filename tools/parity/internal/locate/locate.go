package locate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Location is a 1-based line in a file.
type Location struct {
	File string
	Line int
}

// App returns every line under root containing data-component="<component>",
// skipping node_modules, dist and dot-directories.
func App(root, component string) ([]Location, error) {
	needle := fmt.Sprintf("data-component=%q", component)
	return scan(root, func(path string) bool { return true }, func(line string) bool {
		return strings.Contains(line, needle)
	}, func(name string) bool {
		return name == "node_modules" || name == "dist"
	})
}

// Prototype returns every selector line in *.css files under dir that names
// .<class>; .<class>-y and .<class>_y do not match.
func Prototype(dir, class string) ([]Location, error) {
	re, err := regexp.Compile(`\.` + regexp.QuoteMeta(class) + `($|[^\w-])`)
	if err != nil {
		return nil, fmt.Errorf("compile class pattern: %w", err)
	}
	return scan(dir, func(path string) bool { return filepath.Ext(path) == ".css" }, func(line string) bool {
		t := strings.TrimSpace(line)
		isSelector := strings.HasSuffix(t, "{") || strings.HasSuffix(t, ",")
		return isSelector && re.MatchString(t)
	}, func(string) bool { return false })
}

func scan(root string, wantFile func(string) bool, match func(string) bool, skipDir func(string) bool) ([]Location, error) {
	var hits []Location
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || skipDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !wantFile(path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if match(line) {
				hits = append(hits, Location{File: path, Line: i + 1})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return hits, nil
}
