package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"sync"

	"github.com/thushan/olla/internal/adapter/discovery"
	"github.com/thushan/olla/internal/config"
	"gopkg.in/yaml.v3"

)

var adminLock sync.Mutex


func (a *Application) registerAdminRoutes() {
	a.routeRegistry.RegisterWithMethod("/admin/add-endpoint", a.adminAddEndpointHandler, "Add new Ollama endpoint", "POST")
	a.routeRegistry.RegisterWithMethod("/admin/remove-endpoint", a.adminRemoveEndpointHandler, "Remove endpoint by name", "POST")
	a.routeRegistry.RegisterWithMethod("/admin/reload", a.adminReloadHandler, "Reload endpoints dynamically", "POST")
}

// ──────────────────────────────────────────────────────────────
//  ADD ENDPOINT
// ──────────────────────────────────────────────────────────────
func (a *Application) adminAddEndpointHandler(w http.ResponseWriter, r *http.Request) {
    adminLock.Lock()
    defer adminLock.Unlock()

    var ep config.EndpointConfig
    if err := json.NewDecoder(r.Body).Decode(&ep); err != nil {
        http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
        return
    }

    // 1. Update in-memory config
    a.Config.Discovery.Static.Endpoints = append(
        a.Config.Discovery.Static.Endpoints, ep,
    )

    // 2. Persist YAML
    if a.Config.Filename != "" {
        if err := writeYAML(a.Config.Filename, a.Config); err != nil {
            http.Error(w, "failed to write config: "+err.Error(), http.StatusInternalServerError)
            return
        }
    }

	// Reload repository
	newRepo := discovery.NewStaticEndpointRepository()
	if err := newRepo.LoadFromConfig(r.Context(), a.Config.Discovery.Static.Endpoints); err != nil {
		http.Error(w, "failed to load repository: "+err.Error(), http.StatusInternalServerError)
		return
	}

	a.repository = newRepo
    a.proxyService.UpdateConfig(NewDynamicProxyConfigAdapter(a.Config))

	json.NewEncoder(w).Encode(map[string]string{
        "status": "added2",
    })
}



// ──────────────────────────────────────────────────────────────
//  REMOVE ENDPOINT
// ──────────────────────────────────────────────────────────────
func (a *Application) adminRemoveEndpointHandler(w http.ResponseWriter, r *http.Request) {
	adminLock.Lock()
	defer adminLock.Unlock()

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Rebuild endpoint list without removed one
	newList := []config.EndpointConfig{}
	for _, e := range a.Config.Discovery.Static.Endpoints {
		if e.Name != req.Name {
			newList = append(newList, e)
		} else {
			a.modelRegistry.RemoveEndpoint(r.Context(), e.URL)
		}
	}
	a.Config.Discovery.Static.Endpoints = newList
	
	// Persist YAML
	if err := writeYAML(a.Config.Filename, a.Config); err != nil {
		http.Error(w, "failed to write config", http.StatusInternalServerError)
		return
	}

	// Reload repository
	newRepo := discovery.NewStaticEndpointRepository()
	if err := newRepo.LoadFromConfig(r.Context(), a.Config.Discovery.Static.Endpoints); err != nil {
		http.Error(w, "failed to load repository: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Update EndpointRepo and discovery service
	a.repository = newRepo

	// Reload proxy
	a.proxyService.UpdateConfig(NewDynamicProxyConfigAdapter(a.Config))
	json.NewEncoder(w).Encode(map[string]string{"status": "removedd"})
}

// ──────────────────────────────────────────────────────────────
//  RELOAD CONFIG (admin API)
// ──────────────────────────────────────────────────────────────
func (a *Application) adminReloadHandler(w http.ResponseWriter, r *http.Request) {
	adminLock.Lock()
	defer adminLock.Unlock()

	if a.Config.Filename == "" {
		http.Error(w, "Config file path not set", http.StatusInternalServerError)
		return
	}

	// Load YAML fresh
	cfg, err := config.Load(a.Config.Filename)
	if err != nil {
		http.Error(w, "Failed to reload config: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Replace in-memory config
	a.Config.Discovery.Static.Endpoints = cfg.Discovery.Static.Endpoints

	// Persist YAML
	if err := writeYAML(a.Config.Filename, a.Config); err != nil {
		http.Error(w, "failed to write config", http.StatusInternalServerError)
		return
	}

	// Reload repository
	newRepo := discovery.NewStaticEndpointRepository()
	if err := newRepo.LoadFromConfig(r.Context(), a.Config.Discovery.Static.Endpoints); err != nil {
		http.Error(w, "failed to load repository: "+err.Error(), http.StatusInternalServerError)
		return
	}

	a.repository = newRepo

	// Reload proxy config
	a.proxyService.UpdateConfig(NewDynamicProxyConfigAdapter(a.Config))

	json.NewEncoder(w).Encode(map[string]string{"status": "reloaded"})
}

// ──────────────────────────────────────────────────────────────
//  UTILS
// ──────────────────────────────────────────────────────────────
func writeYAML(path string, cfg *config.Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
