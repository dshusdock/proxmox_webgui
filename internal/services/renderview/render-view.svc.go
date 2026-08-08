package renderview

import (
	"github.com/dshusdock/proxmox_webgui/config"
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/render"
	"github.com/dshusdock/proxmox_webgui/internal/services/appmgmntsvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/messagebus"
	"github.com/dshusdock/proxmox_webgui/internal/services/session"
	
	"github.com/dshusdock/proxmox_webgui/internal/views/base"

	"github.com/dshusdock/proxmox_webgui/internal/views/headervw"
	
	
	"log/slog"
	"net/http"
	"strings"
)

type RenderView struct {
	App 		*config.AppConfig 
	ViewHandlers 	map[string]con.ViewHandler
}

type DisplayData struct {
	Base 		*con.BaseTemplateparams
	Tmplt   	map[string]*any
}

var RenderViewSvc *RenderView

func MapRenderViewSvc(r *RenderView) {
	RenderViewSvc = r
}

func InitRouteHandlers() {
	// Register the views
	RenderViewSvc.ViewHandlers["basevw"] = base.AppBaseVw.RegisterHandler()
	RenderViewSvc.ViewHandlers["headervw"] = headervw.AppHeaderVw.RegisterHandler()
}

func NewRenderViewSvc(app *config.AppConfig) *RenderView {
	
	obj := &RenderView{
		App: app,
		ViewHandlers: make(map[string]con.ViewHandler),
	}
	RenderViewSvc = obj

	messagebus.GetBus().Subscribe("Event:Click", RenderViewSvc.HandleMBusRequest)
	return RenderViewSvc
	
}

func (rv *RenderView) ProcessInit(w http.ResponseWriter, r *http.Request) {
	slog.Info("Processing Init Event")
	obj := DisplayData{
		Base: nil,
		Tmplt: make(map[string]*any),
	}

	event := con.AppEvent{
		Request: r,
		EventId: con.EVENT_STARTUP,
		EventStr: "loginvw",
	}	

	evt := event.EventStr
	for _, v := range con.APP_VIEWS[evt].Views {
		result := rv.ViewHandlers[v].HandleRequest(w, event)
		obj.Tmplt[v] = &result
	}
	obj.Base = con.GetBaseTemplateObj(con.APP_VIEWS[evt].BaseVals)

	render.RenderAppTemplate(w, nil, obj, con.APP_VIEWS[evt].Tmplt)
	slog.Info("Processing Init Event - Done")
}

func (rv *RenderView) ProcessStateChange(w http.ResponseWriter, r *http.Request) {
	slog.Info("----------[Processing State Change]----------")
	data := r.PostForm

	event := con.AppEvent{
		Type: data.Get("type"),
		Target: data.Get("target"),
		Request: r,
		EventId: con.EVENT_STATECHANGE,		
	}
	
	for _, v := range con.APP_VIEWS["state_change"].Views {
		_ = rv.ViewHandlers[v].HandleRequest(w, event)
	}

	slog.Info("[RendervwSvc]: Processing State Change - Done")
}

func (rv *RenderView)  ProcessEvent(w http.ResponseWriter, r *http.Request ) {

	slog.Info("[RendervwSvc]: ----------[Entering ProcessEvent]----------")
	data := r.PostForm
	lbl := strings.ReplaceAll(data.Get("label"), " ", "")

	event := con.AppEvent{
		Type: data.Get("type"),
		Label: data.Get("label"),
		Request: r,
		EventId: data.Get("event"),
		EventStr: data.Get("view_id") + "_" + data.Get("type") + "_" + lbl,
		ViewStr: data.Get("view_str"),
	}

	slog.Info("[RendervwSvc]: EventStr: ", "value", event.EventStr)

	obj := DisplayData{
		Base: nil,
		Tmplt: make(map[string]*any),
	}

	evt := con.ExtractEventStr(event.EventStr)

	// Verify the user is logged in if not, redirect to login page
	if event.EventStr != "loginvw_btn_Login" && event.EventStr != "loginvw_btn_CreateAccount" && 
		event.EventStr != "createacctvw_btn_Submit" {
		if !session.SessionSvc.SessionMgr.Exists(r.Context(), "LoggedIn") {
			slog.Info("[RendervwSvc]: User not logged in")
			w.Header().Set("HX-Redirect", "/")
			w.WriteHeader(http.StatusOK)
			return
		}
	}
	
	for _, v := range con.APP_VIEWS[evt].Views {
		var result interface{} = nil
		result = rv.ViewHandlers[v].HandleRequest(w, event)
		if result == nil {
			slog.Info("[RendervwSvc]: No view to render")
			return
		}
		obj.Tmplt[v] = &result
		
	}
	if evt == "" {
		slog.Info("[RendervwSvc]: No event to process")
	}
	loggedInBits := appmgmntsvc.GetCurrentLogonState(r.Context())
	obj.Base = con.GetBaseTemplateObj(con.APP_VIEWS[evt].BaseVals | loggedInBits)
	
	if con.APP_VIEWS[evt].Tmplt != con.RM_NONE {
		render.RenderAppTemplate(w, nil, obj, con.APP_VIEWS[evt].Tmplt)
	}
}

func (rv *RenderView) ProcessChangeEvent(w http.ResponseWriter, r *http.Request) {
	slog.Info("[RendervwSvc]: ----------[Processing Change Event]----------")
	data := r.PostForm

	event := con.AppEvent{
		Type: data.Get("type"),
		Label: data.Get("label"),
		Request: r,
		EventId: con.EVENT_CHANGE,
	}

	evt := con.ExtractEventStr(event.EventStr)

	for _, v := range con.APP_VIEWS[evt].Views {
		_ = rv.ViewHandlers[v].HandleRequest(w, event)
	}

	slog.Info("[RendervwSvc]: Processing Change Event - Done")
}


// Deprecated
func (rv *RenderView) ProcessRequest(w http.ResponseWriter, r *http.Request, view string) {
	var rslt any
	var _view int

	ev := con.AppEvent{
		Request: r,
		EventId: con.EVENT_STARTUP,
	}
	
	slog.Info("[RendervwSvc]: - ProcessRequest")
	obj := DisplayData{
		Base: nil,
		Tmplt: make(map[string]*any),
	}

	if (false) { // some special condition) 
		// do something special that returns rslt
	} else {
		rslt = rv.ViewHandlers[view].HandleRequest(w, ev)
	}
	obj.Tmplt[view] = &rslt

	switch view {
	case "basevw":		
		//_view = rslt.(base.BaseVwData).View
		obj.Base = nil
	default:
	}	

	if _view == con.RM_NONE { 
		slog.Info("[RendervwSvc]: No view to render")
		return
	}

	// Now go build the view and render it
	render.RenderAppTemplate(w, nil, obj, _view)
}

func (rv *RenderView) HandleMBusRequest(w http.ResponseWriter, r *http.Request) {
	slog.Info("[RendervwSvc]: - HandleMBusRequest")
    d := r.PostForm
	id := d.Get("view_id")	

	switch id {
	case "basevw":
	}
}
