package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/antiqqt/reponavigator/internal/models"
)

type decisionBody struct {
	Decision    models.HumanPatchDecision `json:"decision"`
	EditedPatch string                    `json:"edited_patch,omitempty"`
	Note        string                    `json:"note,omitempty"`
}

// StartHITL attaches a tiny JSON endpoint that injects decisions into the orchestrator via an async channel.
func StartHITL(addr string, sink chan<- models.HumanPatchResponse, log *slog.Logger) *http.Server {
	if strings.TrimSpace(addr) == "" || sink == nil || log == nil {
		return nil
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/v1/patch-decision", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body decisionBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		select {
		case sink <- models.HumanPatchResponse{
			Decision:    body.Decision,
			EditedPatch: body.EditedPatch,
			Note:        body.Note,
		}:
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"status":"queued"}`))
		default:
			http.Error(w, "decision backlog full", http.StatusServiceUnavailable)
		}
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Info("hitl.http.listen", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("hitl.http.failed", slog.Any("error", err))
		}
	}()
	return srv
}
