package scanner

import (
	"io/fs"
	"path/filepath"
	"strings"
)

func CollectFiles(root string, exclusions []string) ([]string, error) {
	var files []string
	cleanRoot := filepath.Clean(root)

	err := filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == cleanRoot {
			return nil
		}

		rel, err := filepath.Rel(cleanRoot, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)

		if IsExcluded(relSlash, exclusions) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

func IsExcluded(relPath string, exclusions []string) bool {
	norm := strings.TrimPrefix(filepath.ToSlash(relPath), "./")
	base := filepath.Base(norm)

	for _, rawPattern := range exclusions {
		pattern := strings.TrimSpace(filepath.ToSlash(rawPattern))
		if pattern == "" {
			continue
		}

		if matched, err := filepath.Match(pattern, norm); err == nil && matched {
			return true
		}
		if matched, err := filepath.Match(pattern, base); err == nil && matched {
			return true
		}

		dirPrefix := strings.TrimSuffix(pattern, "/*")
		if dirPrefix != pattern && (norm == dirPrefix || strings.HasPrefix(norm, dirPrefix+"/")) {
			return true
		}
	}

	return false
}
