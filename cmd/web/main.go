package main

import (
	"github.com/dshusdock/proxmox_webgui/config"
	"github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/handlers"
	"github.com/dshusdock/proxmox_webgui/internal/services/renderview"
	"github.com/dshusdock/proxmox_webgui/internal/services/session"
	"github.com/dshusdock/proxmox_webgui/internal/services/utilitysvc"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/asaskevich/EventBus"
)

var app config.AppConfig
var BUS interface{}
var BUILD_VERSION string


func main() {
	app = config.AppConfig{}
	configParms := utilitysvc.ReadJsonConfigFile()

	BUS := EventBus.New()
	BUS.Subscribe("Event:Click", func(msg string) {
		slog.Info("Event:Click", "Message", msg)
	})
	
	var programLevel = new(slog.LevelVar) // Info by default
	h := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: programLevel})
	slog.SetDefault(slog.New(h))
	
	// Set the level based on the config file
	switch configParms.LogLevel {
	case "debug":
		programLevel.Set(slog.LevelDebug)
	case "info":
		programLevel.Set(slog.LevelInfo)
	case "error":
		programLevel.Set(slog.LevelError)
	default:
		programLevel.Set(slog.LevelInfo)
	}

	app.InProduction = false
	app.ViewCache = make(map[string]constants.ViewInterface)

	repo := handlers.NewRepo(&app)
	handlers.NewHandlers(repo)

	render := renderview.NewRenderViewSvc(&app)
	renderview.MapRenderViewSvc(render)
	renderview.InitRouteHandlers()

	buildDate := os.Getenv("BUILD_DATE")
	BUILD_VERSION = os.Getenv("BUILD_VERSION")
	
	slog.Info("Build", "Date", buildDate)
	slog.Info("Build", "Version", BUILD_VERSION)
	slog.Info("Starting application -", "Port", configParms.AppPort)
	domain := configParms.Domain //GetOutboundIP()
	slog.Info("Outbound IP", "IP", domain)
	
	// Setup Session Manager
	app.SessionManager = scs.New()
	app.SessionManager.Lifetime = 24 * time.Hour
	app.SessionManager.IdleTimeout = 480 * time.Minute
	app.SessionManager.Cookie.Name = "session_id"
	app.SessionManager.Cookie.Domain = domain //http://dbutil.10.207.232.138.nip.io/
	//app.SessionManager.Cookie.Domain = "dbutil.10.207.232.138.nip.io"
	app.SessionManager.Cookie.HttpOnly = true
	app.SessionManager.Cookie.Persist = true

	// Set the cookie to be secure if in production
	// set this to false to get kc3 to work
	if configParms.Secure {
		app.SessionManager.Cookie.Secure = true
	} else {	
		app.SessionManager.Cookie.Secure = false
	}

	// app.SessionManager.Cookie.Path = "/exops/"
	// app.SessionManager.Cookie.SameSite = http.SameSiteStrictMode
	session.SessionSvc.RegisterSessionManager(app.SessionManager)

	slog.Debug("Cookie Domain: ", "Domain", app.SessionManager.Cookie.Domain)
	
	srv := &http.Server{
		Addr:    ":" + fmt.Sprintf("%d", configParms.AppPort),
		Handler: app.SessionManager.LoadAndSave(routes(&app)),
	}

	if configParms.Secure {
		err := srv.ListenAndServeTLS("dev_cert.crt", "private.key")
		if err != nil {
			log.Fatal(err)
		}
	} else {
		err := srv.ListenAndServe()
		if err != nil {
			log.Fatal(err)
		}
	}
}

// Get preferred outbound ip of this machine
func GetOutboundIP() net.IP {
    conn, err := net.Dial("udp", "8.8.8.8:80")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    localAddr := conn.LocalAddr().(*net.UDPAddr)

    return localAddr.IP
}


