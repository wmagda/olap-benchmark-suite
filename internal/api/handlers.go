package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wojciechmagda/olap-benchmark-suite/internal/model"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/store"
)

type Server struct {
	Store *store.Store
}

type recordResponse struct {
	QueryTimeMS int64             `json:"query_time_ms"`
	Record      model.DriveRecord `json:"record"`
}

type listResponse struct {
	QueryTimeMS int64               `json:"query_time_ms"`
	Records     []model.DriveRecord `json:"records"`
	Count       int                 `json:"count"`
}

type failureRatesResponse struct {
	QueryTimeMS int64                      `json:"query_time_ms"`
	Results     []model.FailureRateByModel `json:"results"`
	Count       int                        `json:"count"`
}

type insertResponse struct {
	QueryTimeMS int64 `json:"query_time_ms"`
	ID          int64 `json:"id"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/records", s.handleListRecords)
	mux.HandleFunc("GET /api/records/{id}", s.handleGetRecord)
	mux.HandleFunc("POST /api/records", s.handleInsertRecord)
	mux.HandleFunc("GET /api/stats/failure-rates-by-model", s.handleFailureRates)
}

func (s *Server) handleListRecords(w http.ResponseWriter, r *http.Request) {
	filter := store.ListFilter{
		Model:        r.URL.Query().Get("model"),
		SerialNumber: r.URL.Query().Get("serial_number"),
		Date:         r.URL.Query().Get("date"),
		DateFrom:     r.URL.Query().Get("date_from"),
		DateTo:       r.URL.Query().Get("date_to"),
		Limit:        parseLimit(r.URL.Query().Get("limit"), 100, 1000),
		Offset:       parseOffset(r.URL.Query().Get("offset")),
	}

	start := time.Now()
	records, err := s.Store.List(r.Context(), filter)
	queryMS := time.Since(start).Milliseconds()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if records == nil {
		records = []model.DriveRecord{}
	}
	writeJSON(w, http.StatusOK, listResponse{
		QueryTimeMS: queryMS,
		Records:     records,
		Count:       len(records),
	})
}

func (s *Server) handleGetRecord(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid id"))
		return
	}

	start := time.Now()
	record, err := s.Store.GetByID(r.Context(), id)
	queryMS := time.Since(start).Milliseconds()
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, recordResponse{
		QueryTimeMS: queryMS,
		Record:      record,
	})
}

func (s *Server) handleInsertRecord(w http.ResponseWriter, r *http.Request) {
	var rec model.DriveRecord
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if rec.SerialNumber == "" || rec.Model == "" || rec.Date.IsZero() {
		writeError(w, http.StatusBadRequest, errors.New("date, serial_number, and model are required"))
		return
	}

	start := time.Now()
	id, err := s.Store.Insert(r.Context(), rec)
	queryMS := time.Since(start).Milliseconds()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusCreated, insertResponse{
		QueryTimeMS: queryMS,
		ID:          id,
	})
}

func (s *Server) handleFailureRates(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	results, err := s.Store.FailureRatesByModel(r.Context())
	queryMS := time.Since(start).Milliseconds()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if results == nil {
		results = []model.FailureRateByModel{}
	}
	writeJSON(w, http.StatusOK, failureRatesResponse{
		QueryTimeMS: queryMS,
		Results:     results,
		Count:       len(results),
	})
}

func parseLimit(raw string, defaultLimit, maxLimit int) int {
	if raw == "" {
		return defaultLimit
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultLimit
	}
	if v > maxLimit {
		return maxLimit
	}
	return v
}

func parseOffset(raw string) int {
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, errorResponse{Error: err.Error()})
}
