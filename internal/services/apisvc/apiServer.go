package apisvc

import (
	"bytes"
	"crypto/tls"
	"github.com/dshusdock/proxmox_webgui/internal/constants"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type APIServer struct{
	ApiServerIP   string
	ApiServerPort string
	Client        *http.Client
}

var AppAPIServer *APIServer

type LoginCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   string `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

func init() {
	// Create HTTP client with TLS configuration for development
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // Skip certificate verification for development
			},
		},
	}
	
	AppAPIServer = &APIServer{
		//ApiServerIP:   "10.207.232.202",
		ApiServerIP:   "api-server",
		ApiServerPort: "3000",
		Client:        client,
	}
}

func (a *APIServer) GetAPIClient() *http.Client {
	return a.Client
}

func (a *APIServer) PerformApiCall(payload map[string]interface{}, apiURL string) error {

	token := a.LogIntoAPIServer()

	payloadBytes, _ := json.Marshal(payload)

	// Create request and use configured client
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		slog.Error("Error creating request", "error", err)
		return err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	
	// Use the configured client with TLS settings
	resp, err := a.Client.Do(req)
	if err != nil {
		slog.Error("Error making API call", "error", err)
		return err
	}
	defer resp.Body.Close()

	// handle response
	if resp.StatusCode != http.StatusOK {
		// Read error response body for debugging
		body, _ := io.ReadAll(resp.Body)
		slog.Error("API call failed", "status", resp.Status, "response_body", string(body))
		return err
	}

	slog.Info("API call successful", "status", resp.Status)
	return nil
}

func (a *APIServer) RetrieveUnigyDataResults(apiURL string) (*http.Response, error) {

	token := a.LogIntoAPIServer()

	// Create request and use configured client
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		slog.Error("Error creating request", "error", err)
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	
	// Use the configured client with TLS settings
	resp, err := a.Client.Do(req)
	if err != nil {
		slog.Error("Error making API call", "error", err)
		return nil, err
	}

	// convert json response to auditResults
	if resp.StatusCode != http.StatusOK {
		// Read error response body for debugging
		body, _ := io.ReadAll(resp.Body)
		slog.Error("API call failed", "status", resp.Status, "response_body", string(body))
		return nil, err
	}

	return resp, nil
}

func (a *APIServer) GetAPIServerAddress() string {
	return a.ApiServerIP + ":" + a.ApiServerPort
}

func (a *APIServer) LogIntoAPIServer() TokenResponse{
	var tokenResponse TokenResponse
	// implement login logic if needed
	slog.Info("Logging into API Server at " + a.GetAPIServerAddress())

	// Example login logic
	loginCreds := LoginCredentials{
		Username: "dave", 
		Password: "dave",
	}
	loginPayload, _ := json.Marshal(loginCreds)
	
	// Create request and use configured client
	req, err := http.NewRequest("POST", "https://"+a.GetAPIServerAddress()+"/api/login", bytes.NewBuffer(loginPayload))
	if err != nil {
		slog.Error("Error creating login request", "error", err)
		return TokenResponse{}
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	// Use the configured client with TLS settings
	resp, err := a.Client.Do(req)
	if err != nil {
		slog.Error("Error logging into API server", "error", err)
		return TokenResponse{}
	}
	defer resp.Body.Close()
	
	// handle response, store auth tokens, etc.
	if resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK {
		slog.Info("Login successful")
		
		// Parse the clean JSON token response		
		if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
			slog.Error("Error decoding token response", "error", err)
			return TokenResponse{}
		}
		
		slog.Info("Login successful", "access_token", tokenResponse.AccessToken, "expires_in", tokenResponse.ExpiresIn, "token_type", tokenResponse.TokenType)
		
		// TODO: Store the token for future API calls
		// You might want to add a field to APIServer struct to store the token

	} else {
		slog.Error("Login failed", "status", resp.Status)
		
		// Read error response for debugging
		body, _ := io.ReadAll(resp.Body)
		slog.Error("Login error response", "body", string(body))
	}
	return tokenResponse
}

// Poll the remote job status from the API server
func (a *APIServer) PollRemoteJobStatus(jobID string) (constants.JobStatus, error) {
	apiURL := "https://" + a.GetAPIServerAddress() + "/api/job/status?job_id=" + jobID

	resp, err := a.RetrieveUnigyDataResults(apiURL)
	if err != nil {
		slog.Error("Error polling remote job status", "error", err)
		return constants.JobStatus{}, err
	}
	defer resp.Body.Close()

	// Parse the response to get job status
	var statusResponse constants.JobStatus

	if err := json.NewDecoder(resp.Body).Decode(&statusResponse); err != nil {
		slog.Error("Error decoding job status response", "error", err)
		return constants.JobStatus{}, err
	}

	slog.Info("Polled remote job status", "job_id", jobID, "status", statusResponse)
	return statusResponse, nil
}




