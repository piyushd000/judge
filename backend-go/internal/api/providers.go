package api

import (
	"net/http"

	"judge/internal/keystore"
	"judge/internal/models"
	"judge/internal/providers"
)

// ListProviders GET /api/providers
func ListProviders(w http.ResponseWriter, r *http.Request) {
	configured := keystore.Store.ListConfigured()
	result := []models.ProviderStatus{}
	for _, adapter := range providers.List() {
		cfg, ok := configured[adapter.ID()]
		hasKey := ok && cfg.APIKey != ""
		if adapter.ID() == "mock" {
			hasKey = true
		}
		var baseURL *string
		var temperature, maxTokens *float64
		var organizationID *string
		if ok {
			baseURL = cfg.BaseURL
			organizationID = cfg.OrganizationID
			if cfg.Temperature != nil {
				v := *cfg.Temperature
				temperature = &v
			}
			if cfg.MaxTokens != nil {
				v := float64(*cfg.MaxTokens)
				maxTokens = &v
			}
		}
		if temperature == nil {
			v := 0.7
			temperature = &v
		}
		if maxTokens == nil {
			v := 4096.0
			maxTokens = &v
		}
		// Marshal max_tokens as int in JSON (the struct uses *float64 for temp).
		result = append(result, models.ProviderStatus{
			ProviderID:      adapter.ID(),
			DisplayName:     adapter.DisplayName(),
			HasKey:          hasKey,
			BaseURL:         baseURL,
			Temperature:     temperature,
			MaxTokens:       intPtr(maxTokens),
			OrganizationID:  organizationID,
			AvailableModels: adapter.DefaultModels(),
		})
	}
	writeJSON(w, 200, result)
}

func intPtr(f *float64) *int {
	if f == nil {
		return nil
	}
	v := int(*f)
	return &v
}

// SaveProviderKey POST /api/providers/key
func SaveProviderKey(w http.ResponseWriter, r *http.Request) {
	var keyIn models.ProviderKeyIn
	if err := decodeJSON(r, &keyIn); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	adapter := providers.Get(keyIn.ProviderID)
	if adapter == nil {
		apiError(w, 400, "Unknown provider "+keyIn.ProviderID)
		return
	}
	keystore.Store.SetKey(keyIn.ProviderID, keyIn.APIKey, keyIn.BaseURL, keyIn.Temperature, keyIn.MaxTokens, keyIn.OrganizationID)
	writeJSON(w, 200, map[string]interface{}{"status": "saved", "provider_id": keyIn.ProviderID})
}

// RemoveProviderKey DELETE /api/providers/{provider_id}
func RemoveProviderKey(w http.ResponseWriter, r *http.Request) {
	providerID := r.PathValue("provider_id")
	keystore.Store.RemoveKey(providerID)
	writeJSON(w, 200, map[string]interface{}{"status": "removed", "provider_id": providerID})
}

// TestProviderConnection POST /api/providers/test
func TestProviderConnection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProviderID string  `json:"provider_id"`
		APIKey     *string `json:"api_key"`
		BaseURL    *string `json:"base_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	adapter := providers.Get(req.ProviderID)
	if adapter == nil {
		apiError(w, 400, "Unknown provider "+req.ProviderID)
		return
	}

	apiKey := ""
	if req.APIKey != nil && *req.APIKey != "" {
		apiKey = *req.APIKey
	} else if k := keystore.Store.GetKey(req.ProviderID); k != nil {
		apiKey = *k
	}
	baseURL := ""
	if req.BaseURL != nil && *req.BaseURL != "" {
		baseURL = *req.BaseURL
	} else if b := keystore.Store.GetBaseURL(req.ProviderID); b != nil {
		baseURL = *b
	}

	if apiKey == "" && req.ProviderID != "mock" {
		apiError(w, 400, "API key is required to test connection")
		return
	}

	isConnected := adapter.TestConnection(apiKey, baseURL)
	modelsList := []string{}
	if isConnected {
		modelsList = adapter.ListModels(apiKey, baseURL)
	}
	if len(modelsList) == 0 {
		modelsList = adapter.DefaultModels()
	}
	writeJSON(w, 200, map[string]interface{}{
		"provider_id": req.ProviderID,
		"connected":   isConnected,
		"models":      modelsList,
	})
}
