package workflow

import (
	"calibration-orchestrator/internal/codec"
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/service"
	"errors"
	"net/http"
)

type Server struct{ app Application }

func NewServer(app Application) *Server { return &Server{app: app} }
func (s *Server) Handler() http.Handler { return http.HandlerFunc(s.serveHTTP) }

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
		codec.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.Method == http.MethodGet && stringsHasPrefix(r.URL.Path, "/equipment/") {
		s.getEquipment(w, r)
		return
	}
	if r.Method == http.MethodPost && r.URL.Path == "/calibrations" {
		s.submit(w, r)
		return
	}
	if r.Method == http.MethodPost && IsReviewPath(r.URL.Path) {
		s.review(w, r)
		return
	}
	if r.Method == http.MethodPost && IsDispatchPath(r.URL.Path) {
		s.dispatch(w, r)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/reports/fleet" {
		s.fleet(w, r)
		return
	}
	http.NotFound(w, r)
}

func (s *Server) getEquipment(w http.ResponseWriter, r *http.Request) {
	result, err := s.app.Reporter.ForEquipment(r.Context(), Segment(r.URL.Path, 1))
	s.writeResult(w, http.StatusOK, result, err)
}
func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	var input service.SubmitCalibrationInput
	if err := codec.Decode(r.Body, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}
	result, err := s.app.Services.Calibration.Submit(r.Context(), input)
	s.writeResult(w, http.StatusCreated, result, err)
}
func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	var input service.ReviewInput
	if err := codec.Decode(r.Body, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}
	result, err := s.app.Services.Review.Review(r.Context(), Segment(r.URL.Path, 1), input)
	s.writeResult(w, http.StatusOK, result, err)
}
func (s *Server) dispatch(w http.ResponseWriter, r *http.Request) {
	var input DispatchInput
	if err := codec.Decode(r.Body, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}
	result, err := s.app.Dispatcher.Dispatch(r.Context(), Segment(r.URL.Path, 1), input)
	s.writeResult(w, http.StatusOK, result, err)
}
func (s *Server) fleet(w http.ResponseWriter, r *http.Request) {
	result, err := s.app.Reporter.Fleet(r.Context())
	s.writeResult(w, http.StatusOK, result, err)
}
func (s *Server) writeResult(w http.ResponseWriter, status int, value any, err error) {
	if err == nil {
		codec.WriteJSON(w, status, value)
		return
	}
	if errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrInvalidTransition) || errors.Is(err, domain.ErrScheduleConflict) {
		codec.WriteError(w, http.StatusConflict, err)
		return
	}
	if domain.IsNotFound(err) {
		codec.WriteError(w, http.StatusNotFound, err)
		return
	}
	codec.WriteError(w, http.StatusInternalServerError, err)
}
func stringsHasPrefix(value, prefix string) bool {
	return len(value) >= len(prefix) && value[:len(prefix)] == prefix
}
