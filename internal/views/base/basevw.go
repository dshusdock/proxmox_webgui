package base

import (
	"github.com/dshusdock/proxmox_webgui/config"
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/appmgmntsvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/tables"
	s "github.com/dshusdock/proxmox_webgui/internal/services/session"
	"github.com/dshusdock/proxmox_webgui/internal/services/utilitysvc"
	"encoding/gob"
	"log"
	"log/slog"
	"net/http"
)

///////////////////// Base View //////////////////////
type BaseVw struct {
	App *config.AppConfig
}

var AppBaseVw *BaseVw

func init() {
	AppBaseVw = &BaseVw{
		App: nil,
	}
	gob.Register(BaseVwData{})
}

func (m *BaseVw) RegisterView(app *config.AppConfig) *BaseVw {
	log.Println("Registering AppLayoutVw...")
	AppBaseVw.App = app
	return AppBaseVw
}

func (m *BaseVw) RegisterHandler() con.ViewHandler {
	return &BaseVw{}
}

func (m *BaseVw) HandleRequest(w http.ResponseWriter, event con.AppEvent) any{	
	slog.Info("[basevw] - HandleRequest")
	var obj BaseVwData

	if s.SessionSvc.SessionMgr.Exists(event.Request.Context(), "basevw") {
		obj = s.SessionSvc.SessionMgr.Pop(event.Request.Context(), "basevw").(BaseVwData)
	} else {
		obj = *CreateBaseVwData()	
	}
	obj.ProcessHttpRequest(w, event)	
	
	s.SessionSvc.SessionMgr.Put(event.Request.Context(), "basevw", obj)

	return obj
}


///////////////////// Base View Data //////////////////////

var RED_ERROR_BORDER = "border: 1px solid red"

type BaseVwData struct {
	Base 			*con.BaseTemplateparams
	Data 			[]InputData
	LoggedIn 		bool
	DisplayMsg 		string
	DisplayResponse bool
	ErrorState		bool
}

type InputData struct {
	ForField 		string
	NameField		string
	IdField			string
	TypeField		string
	Label 			string
	Style			string
	
}

func CreateBaseVwData() *BaseVwData {
	return &BaseVwData{
		Base: nil,
		Data: []InputData{
			{
				ForField: "ca_firstname",
				NameField: "firstname",
				IdField: "ca_firstname",
				TypeField: "text",
				Label: "First Name",
				Style: "",
			},
			{
				ForField: "ca_lasttname",
				NameField: "lastname",
				IdField: "ca_lasttname",
				TypeField: "text",
				Label: "Last Name",
				Style: "",
			},
			{
				ForField: "ca_email",
				NameField: "email",
				IdField: "ca_email",
				TypeField: "text",
				Label: "Email",
				Style: "",
			},
			{
				ForField: "ca_username",
				NameField: "username",
				IdField: "ca_username",
				TypeField: "text",
				Label: "Username",
				Style: "",
			},
			{
				ForField: "ca_password",
				NameField: "password",
				IdField: "ca_password",
				TypeField: "password",
				Label: "Password",
				Style: "",
			},
			{
				ForField: "ca_conf_password",
				NameField: "conf_password",
				IdField: "ca_conf_password",
				TypeField: "password",
				Label: "Confirm Password",
				Style: "",
			},
		},
		LoggedIn: false,
		DisplayMsg: "",
		DisplayResponse: false,
		ErrorState: false,
	}
}

func (m *BaseVwData) ProcessHttpRequest(w http.ResponseWriter, event con.AppEvent) *BaseVwData{
	slog.Info("[basevw] - Processing request")
	m.DisplayMsg = ""

	switch(event.EventStr) {
	case "loginvw_btn_CreateAccount":
		m.DisplayMsg = ""
		m.DisplayResponse = false
		m.ErrorState = false
	case "createacctvw_btn_OK":
		if m.ErrorState {
			m.DisplayMsg = ""
			m.DisplayResponse = false
			m.ErrorState = false
			return m
		}
		// Tell HTMX to do a full page reload
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
	case "createacctvw_btn_Submit":
		slog.Info("Create Account")
		user := tables.UserData{
			FirstName: event.Request.PostForm.Get("firstname"),
			LastName: event.Request.PostForm.Get("lastname"),
			Email: event.Request.PostForm.Get("email"),
			Username: event.Request.PostForm.Get("username"),
			Password: nil,
		}
		pass := event.Request.PostForm.Get("password")
		val, _ := utilitysvc.EncryptValue(pass)
		user.Password = val
		
		// Confirm passwords match
		confPass := event.Request.PostForm.Get("conf_password")
		if pass != confPass {
			m.DisplayMsg = "Passwords do not match"
			m.DisplayResponse = true
			m.ErrorState = true
			return m
		}
		
		// Verify user does not already exist
		if tables.Check4Username(user.Username) {
			m.DisplayMsg = "Username already exists"
			m.DisplayResponse = true
			m.ErrorState = true
			return m
		}

		slog.Info("User: ", "user", user)
		err := tables.InsertUserInfo(user)
		if err != nil {
			slog.Error("Error inserting user info: ", "error", err)
			m.DisplayMsg = "Error creating account"
			m.DisplayResponse = true
			m.ErrorState = true
			return m
		}
		m.DisplayMsg = "Account Created"
		m.DisplayResponse = true	

	case "loginvw_btn_Login":
		user := event.Request.PostForm.Get("username")
		pass := event.Request.PostForm.Get("password")
		
		// TEMPORARY: Allow test user to login
		if user == "test" || pass == "test" {
			m.LoggedIn = true
			appmgmntsvc.CreateAppManager(event.Request.Context())
			m.SetupSession(user, w, event.Request)
			return m
		}

		if tables.ValidatePassword(user, pass) {
			m.LoggedIn = true
			appmgmntsvc.CreateAppManager(event.Request.Context())

			m.SetupSession(user, w, event.Request)


		} else {
			m.DisplayMsg = "Invalid Credentials"
			m.DisplayResponse = true
			m.ErrorState = true
		}
	}

	return m
}

func (m *BaseVwData) ProcessMBusRequest(w http.ResponseWriter, r *http.Request) {

}

func (m* BaseVwData) SetupSession(username string, w http.ResponseWriter, r *http.Request) {
	
	if !tables.Check4Username(username) {
		slog.Error("User does not exist: ", "username", username)
		return
	}

	err := s.SessionSvc.SessionMgr.RenewToken(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return 
	}
	str, _ := utilitysvc.GenerateRandomString(20)

	//s.SessionSvc.SessionMgr.Put(r.Context(), "jwt", token)
	s.SessionSvc.SessionMgr.Put(r.Context(), "LoggedIn", true)
	s.SessionSvc.SessionMgr.Put(r.Context(), "userID", str)
	s.SessionSvc.SessionMgr.Put(r.Context(), "username", username)
}

func validateUserInfo(user tables.UserData) bool {
	slog.Info("Validating User Info: ", "value", user)
	return true
}
