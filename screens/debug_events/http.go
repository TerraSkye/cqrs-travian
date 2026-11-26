package debug_events

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"sort"

	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

//go:embed template.html
var templateFS embed.FS

var tmpl = template.Must(template.New("debug_events").ParseFS(templateFS, "template.html"))

type eventEntry struct {
	StreamID      string         `json:"stream_id"`
	Version       uint64         `json:"version"`
	GlobalVersion uint64         `json:"global_version"`
	EventType     string         `json:"event_type"`
	OccurredAt    string         `json:"occurred_at"`
	Payload       map[string]any `json:"payload"`
	PayloadJSON   string         `json:"-"`
}

type viewData struct {
	Entries    []eventEntry
	EventTypes []string
	Selected   string
}

func MakeHttpHandler(r *mux.Router, store cqrs.GlobalReader) {
	r.Methods("GET").Path("/debug/game-events").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var envelopes []*cqrs.Envelope
		for after := uint64(0); ; {
			page, err := store.ReadAll(r.Context(), after, cqrs.ReadOptions{})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			envelopes = append(envelopes, page.Events...)
			if page.AtEnd {
				break
			}
			after = page.Next
		}

		var all []eventEntry
		typeSet := map[string]struct{}{}
		for _, env := range envelopes {

			raw, _ := json.Marshal(env.Event)
			var payload map[string]any
			_ = json.Unmarshal(raw, &payload)
			pretty, _ := json.MarshalIndent(payload, "", "  ")

			eventType := env.Event.EventType()
			typeSet[eventType] = struct{}{}

			all = append(all, eventEntry{
				StreamID:      env.StreamID,
				Version:       env.Version,
				GlobalVersion: env.GlobalPosition,
				EventType:     eventType,
				OccurredAt:    env.OccurredAt.Format("2006-01-02 15:04:05"),
				Payload:       payload,
				PayloadJSON:   string(pretty),
			})
		}

		sort.Slice(all, func(i, j int) bool {
			return all[i].GlobalVersion > all[j].GlobalVersion
		})

		eventTypes := make([]string, 0, len(typeSet))
		for t := range typeSet {
			eventTypes = append(eventTypes, t)
		}
		sort.Strings(eventTypes)

		selected := r.URL.Query().Get("type")
		entries := all
		if selected != "" {
			entries = make([]eventEntry, 0, len(all))
			for _, e := range all {
				if e.EventType == selected {
					entries = append(entries, e)
				}
			}
		}

		if r.URL.Query().Get("format") == "json" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(entries)
			return
		}

		data := viewData{
			Entries:    entries,
			EventTypes: eventTypes,
			Selected:   selected,
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		templateName := "layout"
		if r.Header.Get("HX-Request") == "true" {
			templateName = "rows"
		}

		if err := tmpl.ExecuteTemplate(w, templateName, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}
