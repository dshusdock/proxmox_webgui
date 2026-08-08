package pollersvc

import (
	"github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/apisvc"
	"github.com/dshusdock/proxmox_webgui/internal/services/messagebus"
	"log/slog"
	"time"

	"github.com/asaskevich/EventBus"
)

var PollerSvcInst *PollerSvc

func init() {
	PollerSvcInst = NewPollerSvc()
	slog.Debug("[PollerSvc]: PollerSvc init")
}

type PollerSvc struct {
	Mbus 	EventBus.Bus
	State 	string
	Jobs    map[string]constants.JobStatus
}

func NewPollerSvc() *PollerSvc {
	obj := &PollerSvc{
		Mbus: nil,
		State: "Idle",
		Jobs: make(map[string]constants.JobStatus),
	}
	messagebus.GetBus().Subscribe("Event:Poll", obj.Poll)
	return obj
}

func (m *PollerSvc) RegisterJob(id string, passThru bool) {
	slog.Debug("[PollerSvc]: Registering Job", "id", id)
	m.Jobs[id] = constants.JobStatus{
		Id:     id,
		Status: "Started",
		StopChan: make(chan struct{}),
	}
}

func (m *PollerSvc) Poll(id string) string{
	slog.Debug("[PollerSvc]: Polling", "id", id)
	if job, exists := m.Jobs[id]; exists {
		return job.Status
	} else {
		slog.Warn("[PollerSvc]: Job not found", "id", id)
		return "Job not found"
	}
}

func (m *PollerSvc) StartPolling(id string) {
	slog.Debug("[PollerSvc]: PollerSvc: StartPolling", "id", id)

	// spawn a goroutine to simulate polling
	go func() {
		for i := 0; i <= 60; i++ {
			
			status := m.Poll(id)
			slog.Debug("[PollerSvc]: Polling status", "id", id, "status", status)

			// simulate work
			time.Sleep(1 * time.Second)
		}
	}()
}

func (m *PollerSvc) StartRemotePoll(id string) {
	slog.Debug("[PollerSvc]: PollerSvc: StartRemotePoll", "id", id)

	// Create a stop channel to control the goroutine
	stopChan := make(chan struct{})

	// spawn a goroutine to simulate polling
	go func() {
		defer close(stopChan) // Close channel when goroutine exits
		
		for i := 0; i <= 60; i++ {
			select {
			case <-stopChan:
				slog.Debug("[PollerSvc]: Stopping remote poll", "id", id)
				return
			default:
				// Continue with normal polling
				slog.Debug("[PollerSvc]: PollerSvc: Polling remote job status", "id", id)
				status, err := apisvc.AppAPIServer.PollRemoteJobStatus(id)
				if err != nil {
					slog.Error("[PollerSvc]: Error polling remote job status", "id", id, "error", err)
					return
				}
				m.Jobs[id] = status
				if status.Status == "Audit Completed" || status.Status == "Failed" {
					slog.Info("[PollerSvc]: Remote job completed or failed", "id", id, "status", status.Status)
					return
				}
				
				slog.Debug("[PollerSvc]: Polling status", "id", status.Id, "status", status.Status)

				// simulate work with interruptible sleep
				select {
				case <-stopChan:
					slog.Debug("[PollerSvc]: Stopping remote poll during sleep", "id", id)
					return
				case <-time.After(1 * time.Second):
					// Continue after 1 second
				}
			}
		}
	}()
	
	// Update the job's stop channel more cleanly
	if job, exists := m.Jobs[id]; exists {
		job.StopChan = stopChan
		m.Jobs[id] = job
	}
	return 
}

func (m *PollerSvc) StopRemotePoll(id string) {
    if job, exists := m.Jobs[id]; exists {
        if job.StopChan != nil {
            close(job.StopChan)
            slog.Debug("[PollerSvc]: Stopped remote poll", "id", id)
        }
    } else {
        slog.Warn("[PollerSvc]: Cannot stop - job not found", "id", id)
    }
}


func (m *PollerSvc) GetState(id string) string {
	if job, exists := m.Jobs[id]; exists {
		return job.Status
	}
	return "Job not found"
}

