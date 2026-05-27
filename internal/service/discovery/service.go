package discovery

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"v8_cache_cleaner/internal/domain"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Discover() domain.PageData {
	configPath := detectConfigPath()
	cacheRoots := detectCacheRoots()
	result := domain.PageData{
		ConfigPath: configPath,
		CacheRoots: cacheRoots,
	}

	cacheByID, orphans, cacheErrors := scanCacheRoots(cacheRoots)
	result.Errors = append(result.Errors, cacheErrors...)
	result.OrphanCaches = orphans

	if _, err := os.Stat(configPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			result.Errors = append(result.Errors, "Registered infobases file was not found.")
			finalizeResult(&result, cacheByID, nil)
			return result
		}

		result.Errors = append(result.Errors, "Failed to read the registered infobases file: "+err.Error())
		finalizeResult(&result, cacheByID, nil)
		return result
	}
	result.ConfigExists = true

	items, err := parseInfobases(configPath)
	if err != nil {
		result.Errors = append(result.Errors, "Failed to parse ibases.v8i: "+err.Error())
		finalizeResult(&result, cacheByID, nil)
		return result
	}

	finalizeResult(&result, cacheByID, items)
	return result
}

func finalizeResult(result *domain.PageData, cacheByID map[string][]domain.CacheEntry, items []domain.Infobase) {
	knownIDs := make(map[string]struct{})
	for i := range items {
		if items[i].ID != "" {
			knownIDs[normalizeID(items[i].ID)] = struct{}{}
		}
		items[i].Candidates = expectedCachePaths(items[i].ID, result.CacheRoots)
		items[i].CachePaths = append(items[i].CachePaths, cacheByID[normalizeID(items[i].ID)]...)
		sort.Slice(items[i].CachePaths, func(left, right int) bool {
			return items[i].CachePaths[left].Path < items[i].CachePaths[right].Path
		})
		var sizeBytes int64
		for _, cache := range items[i].CachePaths {
			sizeBytes += cache.SizeBytes
		}
		items[i].SizeBytes = sizeBytes
		items[i].SizeText = HumanSize(sizeBytes)
		items[i].Description = strings.TrimSpace(items[i].Description)
		items[i].SearchText = buildInfobaseSearchText(items[i])
	}

	filteredOrphans := make([]domain.CacheEntry, 0, len(result.OrphanCaches))
	for _, orphan := range result.OrphanCaches {
		if _, ok := knownIDs[normalizeID(orphan.ID)]; ok {
			continue
		}
		orphan.SearchText = buildCacheSearchText(orphan)
		filteredOrphans = append(filteredOrphans, orphan)
	}

	for _, cacheList := range cacheByID {
		for _, cache := range cacheList {
			result.TotalBytes += cache.SizeBytes
		}
	}
	result.TotalSize = HumanSize(result.TotalBytes)

	sort.Slice(items, func(left, right int) bool {
		return strings.ToLower(items[left].Name) < strings.ToLower(items[right].Name)
	})
	sort.Slice(filteredOrphans, func(left, right int) bool {
		return filteredOrphans[left].Path < filteredOrphans[right].Path
	})

	result.Infobases = items
	result.OrphanCaches = filteredOrphans
}

func parseInfobases(path string) ([]domain.Infobase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var items []domain.Infobase
	var current *domain.Infobase

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			items = append(items, domain.Infobase{Name: name})
			current = &items[len(items)-1]
			continue
		}

		if current == nil {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)

		switch strings.ToLower(key) {
		case "id":
			current.ID = value
		case "connect":
			current.Connect = value
		case "folder":
			current.Folder = value
		case "descr", "description":
			current.Description = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func scanCacheRoots(roots []string) (map[string][]domain.CacheEntry, []domain.CacheEntry, []string) {
	cacheByID := make(map[string][]domain.CacheEntry)
	var orphans []domain.CacheEntry
	var errs []string

	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			errs = append(errs, fmt.Sprintf("Failed to read cache directory %s: %v", root, err))
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			info, err := entry.Info()
			if err != nil {
				errs = append(errs, fmt.Sprintf("Failed to read directory metadata %s: %v", entry.Name(), err))
				continue
			}

			item := domain.CacheEntry{
				ID:          entry.Name(),
				Path:        filepath.Join(root, entry.Name()),
				Root:        root,
				UpdatedAt:   info.ModTime(),
				DisplayTime: info.ModTime().Format(time.DateTime),
			}
			item.SizeBytes, err = dirSize(item.Path)
			if err != nil {
				errs = append(errs, fmt.Sprintf("Failed to calculate directory size %s: %v", item.Path, err))
			}
			item.SizeText = HumanSize(item.SizeBytes)
			item.SearchText = buildCacheSearchText(item)

			cacheByID[normalizeID(entry.Name())] = append(cacheByID[normalizeID(entry.Name())], item)
			orphans = append(orphans, item)
		}
	}

	return cacheByID, orphans, errs
}

func buildInfobaseSearchText(item domain.Infobase) string {
	parts := []string{
		item.Name,
		item.ID,
		item.Connect,
		item.Folder,
		item.Description,
		item.SizeText,
	}
	parts = append(parts, item.Candidates...)
	for _, cache := range item.CachePaths {
		parts = append(parts, cache.ID, cache.Path, cache.Root, cache.DisplayTime, cache.SizeText)
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func buildCacheSearchText(item domain.CacheEntry) string {
	return strings.ToLower(strings.Join([]string{
		item.ID,
		item.Path,
		item.Root,
		item.DisplayTime,
		item.SizeText,
	}, " "))
}

func expectedCachePaths(id string, roots []string) []string {
	if strings.TrimSpace(id) == "" {
		return nil
	}

	paths := make([]string, 0, len(roots))
	for _, root := range roots {
		paths = append(paths, filepath.Join(root, id))
	}
	return paths
}

func detectConfigPath() string {
	root, err := os.UserConfigDir()
	if err != nil {
		root = "."
	}
	return filepath.Join(root, "1C", "1CEStart", "ibases.v8i")
}

func detectCacheRoots() []string {
	root, err := os.UserCacheDir()
	if err != nil {
		root = "."
	}

	candidates := []string{
		filepath.Join(root, "1C", "1Cv8"),
		filepath.Join(root, "1C", "1cv8"),
		filepath.Join(root, "1C", "1Cv82"),
		filepath.Join(root, "1C", "1cv82"),
	}

	return uniquePaths(candidates)
}

func dirSize(root string) (int64, error) {
	var total int64
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total, err
}

func HumanSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	suffixes := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(size)/float64(div), suffixes[exp])
}

func IsDirectChildOfKnownRoot(target string, roots []string) bool {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	parent := filepath.Dir(absTarget)

	for _, root := range roots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		if samePath(parent, absRoot) {
			return true
		}
	}

	return false
}

func CacheRoots() []string {
	return detectCacheRoots()
}

func uniquePaths(paths []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		key := path
		if runtime.GOOS == "windows" {
			key = strings.ToLower(path)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, path)
	}
	return result
}

func normalizeID(value string) string {
	value = strings.TrimSpace(value)
	if runtime.GOOS == "windows" {
		return strings.ToLower(value)
	}
	return value
}

func samePath(left, right string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
	}
	return filepath.Clean(left) == filepath.Clean(right)
}
