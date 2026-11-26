package debug_console

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/gorilla/mux"
)

type actionView struct {
	Name    string
	Kind    string
	Example string
}

type viewData struct {
	Actions   []actionView
	Selected  string
	Kind      string
	Payload   string
	Result    string
	ResultErr string
	Ran       bool
}

// MakeHttpHandler mounts the debug console at /debug/console: a list of
// every command/query registered on registry, an editable JSON payload
// pre-filled from each Action's Example, and a "Fire" button that invokes
// it directly and shows the result.
func MakeHttpHandler(r *mux.Router, registry *Registry) {
	actions := append([]Action(nil), registry.Actions()...)
	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Kind != actions[j].Kind {
			return actions[i].Kind < actions[j].Kind
		}
		return actions[i].Name < actions[j].Name
	})

	byName := make(map[string]Action, len(actions))
	views := make([]actionView, 0, len(actions))
	for _, a := range actions {
		byName[a.Name] = a
		views = append(views, actionView{Name: a.Name, Kind: a.Kind, Example: a.Example})
	}

	render := func(w http.ResponseWriter, r *http.Request, data viewData) {
		data.Actions = views
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		component := layout(data)
		if r.Header.Get("HX-Request") == "true" {
			component = detail(data)
		}

		if err := component.Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	r.Methods("GET").Path("/debug/console").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		selected := r.URL.Query().Get("action")

		data := viewData{Selected: selected}
		if a, ok := byName[selected]; ok {
			data.Kind = a.Kind
			data.Payload = a.Example
		}

		render(w, r, data)
	})

	r.Methods("POST").Path("/debug/console").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		selected := r.URL.Query().Get("action")

		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		payload := r.FormValue("payload")

		data := viewData{Selected: selected, Payload: payload, Ran: true}

		a, ok := byName[selected]
		if !ok {
			data.ResultErr = "unknown action: " + selected
			render(w, r, data)
			return
		}
		data.Kind = a.Kind

		result, err := a.Run(r.Context(), []byte(payload))
		if err != nil {
			data.ResultErr = err.Error()
		} else {
			pretty, _ := json.MarshalIndent(result, "", "  ")
			data.Result = string(pretty)
		}

		render(w, r, data)
	})
}
