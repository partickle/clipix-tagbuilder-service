package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/partickle/clipix-tagbuilder-service/internal/service/analyzer"
)

const (
	formFileField = "image"
	formURLField  = "image_url"
	formLimit     = "limit"
)

type Handler struct {
	service       analyzer.Service
	logger        *slog.Logger
	maxUploadSize int64
}

type analyzeResponse struct {
	Tags []string `json:"tags"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type jsonAnalyzeRequest struct {
	ImageURL string `json:"image_url"`
	Limit    int    `json:"limit"`
}

var (
	errPayloadTooLarge = errors.New("payload too large")
	errImageTooLarge   = errors.New("image file too large")
)

func New(service analyzer.Service, logger *slog.Logger, maxUploadSize int64) *Handler {
	return &Handler{
		service:       service,
		logger:        logger,
		maxUploadSize: maxUploadSize,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/analyze", h.analyze)
	return requestLogger(h.logger, mux)
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) analyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	req, err := h.parseAnalyzeRequest(r)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errPayloadTooLarge) || errors.Is(err, errImageTooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		writeJSON(w, status, errorResponse{Error: err.Error()})
		return
	}

	tags, err := h.service.Analyze(r.Context(), req)
	if err != nil {
		h.logger.Error("analyze failed", "error", err.Error())
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: "failed to analyze image"})
		return
	}

	writeJSON(w, http.StatusOK, analyzeResponse{Tags: tags})
}

func (h *Handler) parseAnalyzeRequest(r *http.Request) (analyzer.AnalyzeRequest, error) {
	if r.ContentLength > h.maxUploadSize && r.ContentLength > 0 {
		return analyzer.AnalyzeRequest{}, errPayloadTooLarge
	}

	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if strings.EqualFold(mediaType, "multipart/form-data") {
		return h.parseMultipartRequest(r)
	}
	return h.parseJSONRequest(r)
}

func (h *Handler) parseMultipartRequest(r *http.Request) (analyzer.AnalyzeRequest, error) {
	if err := r.ParseMultipartForm(h.maxUploadSize); err != nil {
		return analyzer.AnalyzeRequest{}, errors.New("invalid multipart form")
	}

	limit := parseLimit(r.FormValue(formLimit))
	imageURL := r.FormValue(formURLField)

	file, _, err := r.FormFile(formFileField)
	if err != nil {
		if imageURL == "" {
			return analyzer.AnalyzeRequest{}, analyzer.ErrEmptyInput
		}
		return analyzer.AnalyzeRequest{ImageURL: imageURL, Limit: limit}, nil
	}
	defer file.Close()

	imageData, err := io.ReadAll(io.LimitReader(file, h.maxUploadSize+1))
	if err != nil {
		return analyzer.AnalyzeRequest{}, errors.New("invalid image file")
	}
	if int64(len(imageData)) > h.maxUploadSize {
		return analyzer.AnalyzeRequest{}, errImageTooLarge
	}

	return analyzer.AnalyzeRequest{
		ImageData: imageData,
		ImageURL:  imageURL,
		Limit:     limit,
	}, nil
}

func (h *Handler) parseJSONRequest(r *http.Request) (analyzer.AnalyzeRequest, error) {
	var req jsonAnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return analyzer.AnalyzeRequest{}, errors.New("invalid request body")
	}
	if req.ImageURL == "" {
		return analyzer.AnalyzeRequest{}, analyzer.ErrEmptyInput
	}
	return analyzer.AnalyzeRequest{
		ImageURL: req.ImageURL,
		Limit:    req.Limit,
	}, nil
}

func parseLimit(raw string) int {
	if raw == "" {
		return 0
	}
	limit, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return limit
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
