package handlers

import (
	"github.com/dshusdock/proxmox_webgui/config"
	"github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/apisvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/tables"
	"github.com/dshusdock/proxmox_webgui/internal/services/jwtauthsvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/messagebus"
	"github.com/dshusdock/proxmox_webgui/internal/services/pollersvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/renderview"
	"github.com/dshusdock/proxmox_webgui/internal/services/session"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Repo the repository used by the handlers
var Repo *Repository

// Repository is the repository type
type Repository struct {
	App *config.AppConfig
	MBS messagebus.MessageBusSvc
}

type Response struct {
    Message string `json:"message"`
    Status  int    `json:"status"`
}

func initRouteHandlers() {
	// Register the views
	// Repo.App.ViewCache["basevw"] = base.AppBaseVw.RegisterView(Repo.App)
	// Repo.App.ViewCache["lyoutvw"] = layoutvw.AppLayoutVw.RegisterView(Repo.App)
	// Repo.App.ViewCache["sidenavvw"] = sidenavvw.AppSideNavVw.RegisterView(Repo.App)

}

// http.ResponseWriter, r *http.Request NewRepo creates a new repository
func NewRepo(app *config.AppConfig) *Repository {
	return &Repository{
		App: app,
	}
}

// NewHandlers sets the repository for the handlers
func NewHandlers(r *Repository) {
	Repo = r
	initRouteHandlers()
	//pollersvc.PollerSvcInst.StartPolling()
}

func (m *Repository) Base(w http.ResponseWriter, r *http.Request) {
	slog.Info("Base Handler PATH-", "value", r.URL.Path)
	secureCookie := m.App.SessionManager.Cookie.Secure

	token, _ := jwtauthsvc.CreateToken("dbutil")
	http.SetCookie(w, &http.Cookie{
		HttpOnly: true,
		Expires: time.Now().Add(7 * 24 * time.Hour),
		SameSite: http.SameSiteLaxMode,
		Secure: secureCookie,
		// Must be named "jwt" or else the token cannot be 
		// searched for by jwtauth.Verifier.
		Name:  "jwt", 
		Value: token,
	})
	err := session.SessionSvc.SessionMgr.RenewToken(r.Context())
	if err != nil {
		slog.Info("Error renewing token: ", err)
	}

	renderview.RenderViewSvc.ProcessInit(w, r)

}

func (m *Repository) HandlePoll(w http.ResponseWriter, r *http.Request) {
	// get the id from the request
	slog.Info("Poll Handler PATH-", "path", r.URL.Path)
	id := r.URL.Query().Get("id")
	slog.Info("Poll ID-", "id", id)

	response := Response{
        Message: pollersvc.PollerSvcInst.GetState(id),
        Status:  200,
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}

func (m *Repository) StateChange(w http.ResponseWriter, r *http.Request) {
	slog.Info("State Change Handler PATH-", "path", r.URL.Path)
	renderview.RenderViewSvc.ProcessStateChange(w, r)
}

func (m *Repository) HandleEvents(w http.ResponseWriter, r *http.Request) {

	event_type := constants.EVENT_CLICK
	if r.URL.Path == "/event/element/change" {
		event_type = constants.EVENT_CHANGE
	}

	// For debugging
	//m.checkSessionHandler(w, r)
	
	err := r.ParseForm()
	if err != nil {
		log.Fatal(err)
	}
	data := r.PostForm
	data.Add("event", event_type)
	v_id := data.Get("view_id")

	if v_id == "" {
		_ = fmt.Errorf("no handler for route")
		return
	}
	slog.Info("[Handlers] View ID - ", "view_id", v_id)

	renderview.RenderViewSvc.ProcessEvent(w, r)
}

func (m *Repository) FileUpload(w http.ResponseWriter, r *http.Request) {
	//  Check if user is logged in

/*
	val := m.App.SessionManager.Get(r.Context(), "LoggedIn")
	if val != true {
		// m.App.LoggedIn = false
		slog.Info("User not logged in")
		return
	} else {
		// m.App.LoggedIn = true
	}
*/
	// Parse our multipart form, 10 << 20 specifies a maximum of 10MB of memory
	r.ParseMultipartForm(10 << 20)

	file, _, err := r.FormFile("myFile")
	if err != nil {
		slog.Info("Error Retrieving the File")
		slog.Info(err.Error())
		return
	}
	defer file.Close()

	//p := file_upload.ProcessLabInfo(file)
	//tables.PopulateMasterLayoutFromFile(file)
}

func (m *Repository) checkSessionHandler(w http.ResponseWriter, r *http.Request) {
	// if m.App.SessionManager.Exists(r.Context(), "session_id") {
    //     fmt.Println(w, "Session is active")
    // } else {
    //     fmt.Println(w, "Session has expired or does not exist")
    // }

	keys := m.App.SessionManager.Keys(r.Context())
	for _, key := range keys {
		slog.Debug("Key: ", "", key)
	}

}

func (m *Repository) ApiLogin(w http.ResponseWriter, r *http.Request) {

	if !validateLogin(w, r) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken := jwtauthsvc.CreateApiToken(w)
	// Return the token (JSON shown). Alternative: set an HttpOnly cookie named "jwt".
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   "900", // seconds
	})
}

func (m *Repository) HandleAPIEvents(w http.ResponseWriter, r *http.Request) {
	apisvc.APISvc.HandleEvents(w, r)
}

func validateLogin(w http.ResponseWriter, r *http.Request) bool{
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}

	// (Optional) guard on content type
	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.HasPrefix(ct, "application/json") {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return false
	}

	// Protect against huge bodies (1MB here); server-only helper
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // catch unwanted fields early

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := dec.Decode(&creds)
	if err != nil {
	}

	// Ensure there’s only a single JSON value in the body
	if dec.More() {
		http.Error(w, "body must contain a single JSON object", http.StatusBadRequest)
		return false
	}

	// Validate creds.Username and creds.Password against your database
	if tables.ValidatePassword(creds.Username, creds.Password) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "ok: %#v\n", creds)
		return true
	} else {
		
		return false
	}
}

