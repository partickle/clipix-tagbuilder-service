package http

import (
	"encoding/json"
	"net/http"

	"github.com/partickle/clipix-tagbuilder-service/internal/vision"
)

const defaultLabelLimit = 10

type Handler struct {
	visionClient *vision.Client
}

type tagsRequest struct {
	ImageURI string `json:"image_uri"`
	Limit    int    `json:"limit,omitempty"`
}

type tagsResponse struct {
	Tags []string `json:"tags"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(visionClient *vision.Client) *Handler {
	return &Handler{
		visionClient: visionClient,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/v1/tags", h.tagsByImage)
	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) tagsByImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req tagsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.ImageURI == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "image_uri is required"})
		return
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLabelLimit
	}

	tags, err := h.visionClient.TagsByImageURI(r.Context(), req.ImageURI, limit)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, tagsResponse{Tags: tags})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
