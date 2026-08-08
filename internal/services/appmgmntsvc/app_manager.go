package appmgmntsvc

import (
	"context"
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/session"
	"encoding/gob"
	"log/slog"
	"os"
)

type UserInfo struct {
	Username 	string
	LoggedIn 	bool
	DBHost 		string
	DBName 		string
}

type AppManagerData struct {
	Users 			[]UserInfo
	AppMode 		int
	TableName 		string
	BuildVersion 	string
}

func NewAppManager() *AppManagerData {
	return &AppManagerData{
		Users: 	[]UserInfo{},
		AppMode: con.HOME,
		BuildVersion: os.Getenv("BUILD_VERSION"),
	}
}

func init() {
	gob.Register(AppManagerData{})
	slog.Debug("[AppManager]: AppManagerData init")
}

func (m *AppManagerData) GetBuildVersion() string {
	return m.BuildVersion
}

func CreateAppManager(ctx context.Context) {
	slog.Debug("[AppManager]: Creating AppManager")
	obj := NewAppManager()
	session.SessionSvc.SessionMgr.Put(ctx, "AppManager", obj)
}

func GetAppManager(ctx context.Context) *AppManagerData {
	var obj AppManagerData
	if session.SessionSvc.SessionMgr.Exists(ctx, "AppManager") {
		obj = session.SessionSvc.SessionMgr.Get(ctx, "AppManager").(AppManagerData)
		return &obj
	}
	return nil
}

func GetCurrentLogonState(ctx context.Context) con.Bits {
	obj := session.SessionSvc.SessionMgr.Get(ctx, "AppManager")
	if obj == nil {
		return con.BIT_NONE
	}
	return con.BIT_LoggedIn	
}

func SetAppMode(ctx context.Context, mode int) {
	var obj AppManagerData

	slog.Debug("[AppManager]: Setting AppMode", "mode", mode)

	if session.SessionSvc.SessionMgr.Exists(ctx, "AppManager") {
		obj = session.SessionSvc.SessionMgr.Get(ctx, "AppManager").(AppManagerData)
		obj.AppMode = mode
		session.SessionSvc.SessionMgr.Put(ctx, "AppManager", obj)
	} else {
		slog.Error("[AppManager]: AppManager session object not found")
	}
}

func GetAppMode(ctx context.Context) int {	
	obj := session.SessionSvc.SessionMgr.Get(ctx, "AppManager")
	if obj == nil {
		return con.NONE
	}
	return obj.(AppManagerData).AppMode
}

func GetUserAuditList(ctx context.Context) []string {
	obj := session.SessionSvc.SessionMgr.Get(ctx, "AppManager")
	if obj == nil {
		return nil
	}
	return []string{"User1", "User2", "User3"}
}

func SetTableName(ctx context.Context, tableName string) {
	var obj AppManagerData

	slog.Debug("[AppManager]: Setting TableName", "tableName", tableName)

	if session.SessionSvc.SessionMgr.Exists(ctx, "AppManager") {
		obj = session.SessionSvc.SessionMgr.Get(ctx, "AppManager").(AppManagerData)
		obj.TableName = tableName
		session.SessionSvc.SessionMgr.Put(ctx, "AppManager", obj)
	} else {
		slog.Error("[AppManager]: AppManager session object not found")
	}
}
func GetTableName(ctx context.Context) string {
	obj := session.SessionSvc.SessionMgr.Get(ctx, "AppManager")
	if obj == nil {
		return ""
	}
	return obj.(AppManagerData).TableName
}