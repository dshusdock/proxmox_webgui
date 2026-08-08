package headervw

import (
	"github.com/dshusdock/proxmox_webgui/config"
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/appmgmntsvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/session"
	"encoding/gob"
	"encoding/json"
	"log/slog"
	"net/http"
)

type HeaderVw struct {
	App *config.AppConfig
}

var AppHeaderVw *HeaderVw

func init() {
	AppHeaderVw = &HeaderVw{
		App: nil,
	}
	gob.Register(AppHeaderVwData{})
	gob.Register(HeaderItem{})
}

func (m *HeaderVw) RegisterHandler() con.ViewHandler {
	return &HeaderVw{}
}

func (m *HeaderVw) HandleRequest(w http.ResponseWriter, event con.AppEvent) any {
	slog.Info("[HeaderVw] - HandleRequest")
	var obj AppHeaderVwData

	if session.SessionSvc.SessionMgr.Exists(event.Request.Context(), "HeaderVw") {
		obj = session.SessionSvc.SessionMgr.Pop(event.Request.Context(), "HeaderVw").(AppHeaderVwData)
	} else {
		obj = *CreateHeaderVwData()	
	}

	obj.ProcessHttpRequest(w, event)	
	session.SessionSvc.SessionMgr.Put(event.Request.Context(), "HeaderVw", obj)

	return obj
}
 
///////////////////// Layout View Data //////////////////////

type AppHeaderVwData struct {
	Base *con.BaseTemplateparams
	Data []HeaderItem
	BuildVersion string
}

type HeaderItem struct {
	ID 				string
	Lbl     		string
	Class			string
}

type DropDownData struct {
	Class string
	Style string
}

func CreateHeaderVwData() *AppHeaderVwData {
	return &AppHeaderVwData{
		Base: nil,
		Data: []HeaderItem{
			{"BTN_Home", "Home", ""},		
			{"BTN_Query", "Query", ""},		
			{"BTN_Audit", "Audit", ""},		
			{"BTN_LoadDB", "Load DB", ""},		
			{"BTN_Queries", "DB Queries", ""},	
			{"BTN_RemTasks", "Rem Tasks", ""},		
			{"BTN_TableMapper", "Table Mapper", ""},		
			{"BTN_ColumnFinder", "Column Finder", ""},		
			{"BTN_Tools", "Tools", ""},		
			{"BTN_Logout", "Logout", ""},		
			
		},
		BuildVersion: "v" + appmgmntsvc.NewAppManager().GetBuildVersion(),
	}
}

type SomeStruct struct{
	Result string	`json:"result"`
}

func SomeHandler(w http.ResponseWriter, r *http.Request) {
    data := SomeStruct{ Result: "success" }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(data)
}

func (m *AppHeaderVwData) ProcessHttpRequest(w http.ResponseWriter, event con.AppEvent) *AppHeaderVwData{
	slog.Info("[HeaderVwData]: - ProcessHttpRequest")
	slog.Debug("[HeaderVwData]: event.Label: ", "value", event.Label)

	switch event.EventStr {
	case "headervw_btn_Logout":
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
		return m
	case "headervw_btn_Query":
		appmgmntsvc.SetAppMode(event.Request.Context(), con.QUERY)
	case "headervw_btn_Audit":
		appmgmntsvc.SetAppMode(event.Request.Context(), con.AUDIT)		
	case "headervw_btn_DBQueries":
		appmgmntsvc.SetAppMode(event.Request.Context(), con.DBQUERY)
	case "headervw_btn_Home":
		appmgmntsvc.SetAppMode(event.Request.Context(), con.HOME)
	default:
		//appmgmntsvc.SetAppMode(event.Request.Context(), con.QUERY)	
	}
		
	if event.EventId == con.EVENT_STARTUP {
		return m
	}
	return m
}


