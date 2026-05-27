package web

import (
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"v8_cache_cleaner/internal/domain"
	"v8_cache_cleaner/internal/service/discovery"
)

type DiscoveryService interface {
	Discover() domain.PageData
}

type Handler struct {
	tpl       *template.Template
	discovery DiscoveryService
}

func NewHandler(discoverySvc DiscoveryService) (*Handler, error) {
	tpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}

	return &Handler{
		tpl:       tpl,
		discovery: discoverySvc,
	}, nil
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.handleDashboard)
	mux.HandleFunc("/infobases", h.handleInfobases)
	mux.HandleFunc("/orphans", h.handleOrphans)
	mux.HandleFunc("/delete", h.handleDelete)
	return logRequests(mux)
}

func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	h.renderPage(w, r, "dashboard", "Overview")
}

func (h *Handler) handleInfobases(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/infobases" {
		http.NotFound(w, r)
		return
	}

	h.renderPage(w, r, "infobases", "Registered Infobases")
}

func (h *Handler) handleOrphans(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/orphans" {
		http.NotFound(w, r)
		return
	}

	h.renderPage(w, r, "orphans", "Orphaned Cache")
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	target := filepath.Clean(r.Form.Get("path"))
	if target == "." || target == "" {
		http.Error(w, "cache path is required", http.StatusBadRequest)
		return
	}

	if !discovery.IsDirectChildOfKnownRoot(target, discovery.CacheRoots()) {
		http.Error(w, "cache path is outside known roots", http.StatusBadRequest)
		return
	}

	if err := osRemoveAll(target); err != nil {
		http.Redirect(w, r, buildRedirectTarget(r, "Failed to delete cache: "+err.Error()), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, buildRedirectTarget(r, "Cache deleted: "+target), http.StatusSeeOther)
}

var osRemoveAll = func(path string) error {
	return osRemoveAllImpl(path)
}

func (h *Handler) renderPage(w http.ResponseWriter, r *http.Request, currentPage, pageTitle string) {
	data := h.discovery.Discover()
	data.Title = "v8_cache_cleaner"
	data.PageTitle = pageTitle
	data.CurrentPage = currentPage
	data.Message = r.URL.Query().Get("message")

	if err := h.tpl.ExecuteTemplate(w, "page", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildRedirectTarget(r *http.Request, message string) string {
	target := strings.TrimSpace(r.Form.Get("return_to"))
	if target == "" || !strings.HasPrefix(target, "/") {
		target = "/"
	}
	return target + "?message=" + url.QueryEscape(message)
}
