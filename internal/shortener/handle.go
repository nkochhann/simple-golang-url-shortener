package shortener

import (
	"encoding/json"
	"net/http"
	"uuid"
)

type Repository interface {
	Create(*Link)
	Get(uuid.UUID)
}

type LinkHandler struct {
	repo Repository
}

type CreateRequest struct {
	SrcURL string `json:"srcUrl"`
}

func (lh *LinkHandler) HandleCreate(w http.ResponseWriter, r http.Request) {
	// Body limited to 1MB
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)

	var cr CreateRequest
	err := dec.Decode(&cr)
	if err != nil {
		http.Error(w, "Malformed JSON", http.StatusBadRequest)
		return
	}

	link := NewLink(cr.SrcURL)
	lh.repo.Create(link)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	enc := json.NewEncoder(w)
	err = enc.Encode(link)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (lh *LinkHandler) HandleGet(w http.ResponseWriter, r http.Request) {

}
