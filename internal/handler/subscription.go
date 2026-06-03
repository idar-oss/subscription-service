package handler

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    "github.com/sirupsen/logrus"
    "subscription-service/internal/model"
    "subscription-service/internal/service"
)

type SubscriptionHandler struct {
    service *service.SubscriptionService
    log     *logrus.Logger
}

func NewSubscriptionHandler(service *service.SubscriptionService, log *logrus.Logger) *SubscriptionHandler {
    return &SubscriptionHandler{
        service: service,
        log:     log,
    }
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req model.CreateSubscriptionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    subscription, err := h.service.Create(&req)
    if err != nil {
        if strings.Contains(err.Error(), "invalid") {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    response := model.SubscriptionResponse{
        ID:          subscription.ID.String(),
        ServiceName: subscription.ServiceName,
        Price:       subscription.Price,
        UserID:      subscription.UserID.String(),
        StartDate:   subscription.StartDate.Format("01-2006"),
    }

    if subscription.EndDate != nil {
        endDate := subscription.EndDate.Format("01-2006")
        response.EndDate = &endDate
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(response)
}

func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/subscriptions/")
    if id == "" {
        http.Error(w, "ID is required", http.StatusBadRequest)
        return
    }

    subscription, err := h.service.GetByID(id)
    if err != nil {
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    if subscription == nil {
        http.Error(w, "Subscription not found", http.StatusNotFound)
        return
    }

    response := model.SubscriptionResponse{
        ID:          subscription.ID.String(),
        ServiceName: subscription.ServiceName,
        Price:       subscription.Price,
        UserID:      subscription.UserID.String(),
        StartDate:   subscription.StartDate.Format("01-2006"),
    }

    if subscription.EndDate != nil {
        endDate := subscription.EndDate.Format("01-2006")
        response.EndDate = &endDate
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *SubscriptionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    limit := 100
    offset := 0

    if l := r.URL.Query().Get("limit"); l != "" {
        if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
            limit = parsed
        }
    }

    if o := r.URL.Query().Get("offset"); o != "" {
        if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
            offset = parsed
        }
    }

    subscriptions, err := h.service.GetAll(limit, offset)
    if err != nil {
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    response := make([]model.SubscriptionResponse, len(subscriptions))
    for i, sub := range subscriptions {
        response[i] = model.SubscriptionResponse{
            ID:          sub.ID.String(),
            ServiceName: sub.ServiceName,
            Price:       sub.Price,
            UserID:      sub.UserID.String(),
            StartDate:   sub.StartDate.Format("01-2006"),
        }
        if sub.EndDate != nil {
            endDate := sub.EndDate.Format("01-2006")
            response[i].EndDate = &endDate
        }
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/subscriptions/")
    if id == "" {
        http.Error(w, "ID is required", http.StatusBadRequest)
        return
    }

    var req model.UpdateSubscriptionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    subscription, err := h.service.Update(id, &req)
    if err != nil {
        if strings.Contains(err.Error(), "invalid") {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    if subscription == nil {
        http.Error(w, "Subscription not found", http.StatusNotFound)
        return
    }

    response := model.SubscriptionResponse{
        ID:          subscription.ID.String(),
        ServiceName: subscription.ServiceName,
        Price:       subscription.Price,
        UserID:      subscription.UserID.String(),
        StartDate:   subscription.StartDate.Format("01-2006"),
    }

    if subscription.EndDate != nil {
        endDate := subscription.EndDate.Format("01-2006")
        response.EndDate = &endDate
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/subscriptions/")
    if id == "" {
        http.Error(w, "ID is required", http.StatusBadRequest)
        return
    }

    deleted, err := h.service.Delete(id)
    if err != nil {
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    if !deleted {
        http.Error(w, "Subscription not found", http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) GetTotalPrice(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("user_id")
    serviceName := r.URL.Query().Get("service_name")
    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")

    if startDate == "" || endDate == "" {
        http.Error(w, "start_date and end_date are required", http.StatusBadRequest)
        return
    }

    total, err := h.service.GetTotalPrice(userID, serviceName, startDate, endDate)
    if err != nil {
        if strings.Contains(err.Error(), "format") || strings.Contains(err.Error(), "after") {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    response := model.TotalPriceResponse{
        TotalPrice: total,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
