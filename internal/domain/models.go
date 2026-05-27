package domain

import "time"

type Infobase struct {
	Name        string
	ID          string
	Connect     string
	Folder      string
	Description string
	CachePaths  []CacheEntry
	Candidates  []string
	SearchText  string
	SizeBytes   int64
	SizeText    string
}

type CacheEntry struct {
	ID          string
	Path        string
	Root        string
	UpdatedAt   time.Time
	DisplayTime string
	SearchText  string
	SizeBytes   int64
	SizeText    string
}

type PageData struct {
	Title        string
	PageTitle    string
	CurrentPage  string
	ConfigPath   string
	ConfigExists bool
	CacheRoots   []string
	Infobases    []Infobase
	OrphanCaches []CacheEntry
	Errors       []string
	Message      string
	TotalSize    string
	TotalBytes   int64
}
