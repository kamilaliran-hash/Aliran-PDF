package main

// Native "Save As" dialog with a "Save as type" list (like Acrobat). The page asks for the
// dialog, learns which type was chosen, builds the file and sends the bytes back.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type saveFilter struct {
	Name string   `json:"name"`
	Ext  []string `json:"ext"` // without dots; first one is the default
}

type saveReq struct {
	Name    string       `json:"name"` // suggested file name (without extension)
	Idx     int          `json:"idx"`  // index of the open file (its folder is used), -1 if none
	Filters []saveFilter `json:"filters"`
	Index   int          `json:"index"` // 1-based filter selected at start
}

var (
	slotMu   sync.Mutex
	slots    = map[int]string{}
	nextSlot = 1
)

// fixExt makes sure the chosen path carries an extension of the chosen type.
func fixExt(p string, f saveFilter) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
	for _, e := range f.Ext {
		if ext == e {
			return p
		}
	}
	if len(f.Ext) == 0 {
		return p
	}
	return p + "." + f.Ext[0]
}

func registerSaveRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/savedialog", func(w http.ResponseWriter, r *http.Request) {
		var req saveReq
		if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Filters) == 0 {
			http.Error(w, "bad request", 400)
			return
		}
		dir := ""
		if req.Idx >= 0 {
			if p, ok := fileAt(req.Idx); ok {
				dir = filepath.Dir(p)
			}
		}
		if dir == "" {
			if h, err := os.UserHomeDir(); err == nil {
				dir = filepath.Join(h, "Documents")
			}
		}
		if req.Index < 1 || req.Index > len(req.Filters) {
			req.Index = 1
		}
		path, fi, ok, err := saveDialog(req.Name, dir, req.Filters, req.Index)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if !ok {
			writeJSON(w, map[string]any{"cancel": true})
			return
		}
		if fi < 1 || fi > len(req.Filters) {
			fi = req.Index
		}
		path = fixExt(path, req.Filters[fi-1])
		slotMu.Lock()
		id := nextSlot
		nextSlot++
		slots[id] = path
		slotMu.Unlock()
		writeJSON(w, map[string]any{"id": id, "filter": fi, "name": filepath.Base(path), "dir": filepath.Dir(path)})
	})
	// Write the bytes for a dialog result. name="" writes the chosen file itself; otherwise
	// a sibling file in the same folder (used for one image per page).
	mux.HandleFunc("/api/savewrite", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		slotMu.Lock()
		path, ok := slots[id]
		slotMu.Unlock()
		if !ok || r.Method != http.MethodPost {
			http.Error(w, "unknown save", 400)
			return
		}
		if n := r.URL.Query().Get("name"); n != "" {
			path = filepath.Join(filepath.Dir(path), filepath.Base(n))
		}
		if err := saveOver(path, r.Body); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		res := map[string]any{"ok": true, "name": filepath.Base(path)}
		if strings.EqualFold(filepath.Ext(path), ".pdf") {
			res["i"] = addFile(path)
			go touchRecent(path)
		}
		writeJSON(w, res)
	})
}
