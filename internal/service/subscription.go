package service

import (
    "database/sql"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/sirupsen/logrus"
    "subscription-service/internal/model"
    "subscription-service/internal/repository"
)

type SubscriptionService struct {
    repo *repository.SubscriptionRepository
    log  *logrus.Logger
}

func NewSubscriptionService(repo *repository.SubscriptionRepository, log *logrus.Logger) *SubscriptionService {
    return &SubscriptionService{
        repo: repo,
        log:  log,
    }
}

func (s *SubscriptionService) Create(req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
    s.log.WithField("request", req).Info("Creating new subscription")

    userUUID, err := uuid.Parse(req.UserID)
    if err != nil {
        return nil, fmt.Errorf("invalid user_id format: %v", err)
    }

    startDate, err := time.Parse("01-2006", req.StartDate)
    if err != nil {
        return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY: %v", err)
    }

    var endDate *time.Time
    if req.EndDate != nil && *req.EndDate != "" {
        parsed, err := time.Parse("01-2006", *req.EndDate)
        if err != nil {
            return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY: %v", err)
        }
        if parsed.Before(startDate) {
            return nil, fmt.Errorf("end_date must be after start_date")
        }
        endDate = &parsed
    }

    subscription := &model.Subscription{
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      userUUID,
        StartDate:   startDate,
        EndDate:     endDate,
    }

    if err := s.repo.Create(subscription); err != nil {
        return nil, err
    }

    return subscription, nil
}

func (s *SubscriptionService) GetByID(id string) (*model.Subscription, error) {
    uuid, err := uuid.Parse(id)
    if err != nil {
        return nil, fmt.Errorf("invalid id format: %v", err)
    }

    return s.repo.GetByID(uuid)
}

func (s *SubscriptionService) GetAll(limit, offset int) ([]model.Subscription, error) {
    return s.repo.GetAll(limit, offset)
}

func (s *SubscriptionService) Update(id string, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
    uuid, err := uuid.Parse(id)
    if err != nil {
        return nil, fmt.Errorf("invalid id format: %v", err)
    }

    existing, err := s.repo.GetByID(uuid)
    if err != nil {
        return nil, err
    }
    if existing == nil {
        return nil, nil
    }

    updates := make(map[string]interface{})

    if req.ServiceName != nil {
        updates["service_name"] = *req.ServiceName
    }

    if req.Price != nil {
        updates["price"] = *req.Price
    }

    if req.StartDate != nil {
        startDate, err := time.Parse("01-2006", *req.StartDate)
        if err != nil {
            return nil, fmt.Errorf("invalid start_date format: %v", err)
        }
        updates["start_date"] = startDate
    }

    if req.EndDate != nil {
        var endDate *time.Time
        if *req.EndDate != "" {
            parsed, err := time.Parse("01-2006", *req.EndDate)
            if err != nil {
                return nil, fmt.Errorf("invalid end_date format: %v", err)
            }
            endDate = &parsed
        }
        updates["end_date"] = endDate
    }

    if err := s.repo.Update(uuid, updates); err == sql.ErrNoRows {
        return nil, nil
    } else if err != nil {
        return nil, err
    }

    return s.repo.GetByID(uuid)
}

func (s *SubscriptionService) Delete(id string) (bool, error) {
    uuid, err := uuid.Parse(id)
    if err != nil {
        return false, fmt.Errorf("invalid id format: %v", err)
    }

    err = s.repo.Delete(uuid)
    if err == sql.ErrNoRows {
        return false, nil
    }
    if err != nil {
        return false, err
    }

    return true, nil
}

func (s *SubscriptionService) GetTotalPrice(userID, serviceName, startDate, endDate string) (int, error) {
    start, err := time.Parse("01-2006", startDate)
    if err != nil {
        return 0, fmt.Errorf("invalid start_date format: %v", err)
    }

    end, err := time.Parse("01-2006", endDate)
    if err != nil {
        return 0, fmt.Errorf("invalid end_date format: %v", err)
    }

    if end.Before(start) {
        return 0, fmt.Errorf("end_date must be after start_date")
    }

    filter := model.SubscriptionFilter{
        UserID:      userID,
        ServiceName: serviceName,
        StartDate:   start,
        EndDate:     end,
    }

    return s.repo.GetTotalPriceByPeriod(filter)
}