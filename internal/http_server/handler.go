package http_server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"webServerGoSubscription/internal/models"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ResponseString struct {
	Result    string  `json:"result" example:"ok"`
	HasErrors bool    `json:"has_errors" example:"false"`
	Links     *string `json:"links,omitempty"`
}

func (srv *HttpServer) Add(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var subscription models.Subscription

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&subscription); err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("invalid JSON")
		return
	}

	if err := srv.Repository.Add(r.Context(), &subscription); err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("failed to add subscription")
		return
	}

	srv.Logger.Log(logrus.InfoLevel, "successfully add subscription")

	httpOk(w, "ok")
}

func (srv *HttpServer) Get(w http.ResponseWriter, r *http.Request) {
	subId := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(subId, 10, 64)
	if err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn(err.Error())
		return
	}

	sub, err := srv.Repository.GetByID(r.Context(), id)
	if err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn(err.Error())
		return
	}
	if sub == nil {
		httpError(w, "Not found")
		srv.Logger.WithError(err).Warn("Not found")
		return
	}

	respondJSON(w, http.StatusOK, sub)

}

func (srv *HttpServer) GetList(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		httpError(w, err.Error())
		return
	}

	list, err := srv.Repository.GetListByUserId(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		srv.Logger.WithError(err).Warn("failed to get list subscription of user")
		return
	}

	respondJSON(w, http.StatusOK, ListSubscriptions{list})
}

func (srv *HttpServer) Update(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var subscription models.Subscription

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&subscription); err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("invalid JSON")
		return
	}

	if err := srv.Repository.Update(r.Context(), &subscription); err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("failed to update subscription")
		return
	}

	srv.Logger.Log(logrus.InfoLevel, "successfully update subscription")

	httpOk(w, "ok")
}

func (srv *HttpServer) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpError(w, "invalid id")
		srv.Logger.WithError(err).Warn("invalid id")
		return
	}

	if err := srv.Repository.Delete(r.Context(), id); err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("failed to delete subscription")
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (srv *HttpServer) SumByPeriod(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	startDateStr := r.URL.Query().Get("start_date")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		httpError(w, err.Error())
		srv.Logger.WithError(err).Warn("failed to get sum subscription user", err.Error())
		return
	}

	total, err := srv.Repository.GetSumByUserID(r.Context(), userID, serviceName, startDateStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		srv.Logger.WithError(err).Warn("failed to get sum subscription user")
		return
	}

	respondJSON(w, http.StatusOK, SumResponse{TotalPrice: total})
}

func (srv *HttpServer) Health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
