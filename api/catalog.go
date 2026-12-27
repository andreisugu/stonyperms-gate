package api

import (
	"net/http"
	"strings"
)

type backendCatalogRequest struct {
	Server      string              `json:"server"`
	Permissions []string            `json:"permissions"`
	Contexts    map[string][]string `json:"contexts"`
}

type backendCatalogResponse struct {
	OK          bool                `json:"ok"`
	Server      string              `json:"server"`
	Permissions int                 `json:"permissions"`
	Contexts    map[string][]string `json:"contexts,omitempty"`
}

// handleBackendCatalog accepts a non-authoritative permission/context vocabulary
// push from a Paper/Fabric bridge. It only feeds autocomplete and the tree viewer.
func (s *Server) handleBackendCatalog(w http.ResponseWriter, r *http.Request) {
	var req backendCatalogRequest
	if err := decodeStrictSizedJSON(w, r, 2<<20, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	server := strings.TrimSpace(req.Server)
	if server == "" {
		writeError(w, http.StatusBadRequest, "invalid_server", "server is required")
		return
	}
	perms, _ := s.mgr.RegisterBackendCatalog(server, req.Permissions, req.Contexts)
	_, contexts := s.mgr.BackendCatalogSnapshot()
	writeJSON(w, http.StatusOK, backendCatalogResponse{
		OK:          true,
		Server:      server,
		Permissions: perms,
		Contexts:    contexts,
	})
}
