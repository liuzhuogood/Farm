package lanadb

import (
	"encoding/json"
	"io"
	"net/http"
)

func (s *Store) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/adb/lan", func(w http.ResponseWriter, r *http.Request) { s.writeConfig(w) })
	mux.HandleFunc("PUT /api/adb/lan", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Enabled == nil {
			http.Error(w, "enabled 必须为布尔值", http.StatusBadRequest)
			return
		}
		if decoder.Decode(&struct{}{}) != io.EOF {
			http.Error(w, "请求必须为单个 JSON 对象", http.StatusBadRequest)
			return
		}
		if err := s.Set(*body.Enabled); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.writeConfig(w)
	})
}

type configView struct {
	Enabled bool `json:"enabled"`
	Port    int  `json:"port"`
}

func (s *Store) writeConfig(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(configView{Enabled: s.Enabled(), Port: Port})
}
