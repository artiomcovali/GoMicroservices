package ride

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/artiomcovali/rideshare/internal/cache"
	"github.com/artiomcovali/rideshare/internal/models"
)

type Service struct {
	repo  *Repository
	cache *cache.RedisCache
}

func NewService(repo *Repository, cache *cache.RedisCache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) CreateRide(ctx context.Context, riderID int, req models.CreateRideRequest) (*models.Ride, error) {
	ride := &models.Ride{
		RiderID:    riderID,
		PickupLat:  req.PickupLat,
		PickupLng:  req.PickupLng,
		DropoffLat: req.DropoffLat,
		DropoffLng: req.DropoffLng,
	}

	if err := s.repo.CreateRide(ctx, ride); err != nil {
		return nil, err
	}

	// Invalidate available rides cache
	_ = s.cache.Delete(ctx, "rides:available")

	return ride, nil
}

func (s *Service) GetRide(ctx context.Context, rideID int) (*models.Ride, error) {
	// Try cache
	cacheKey := fmt.Sprintf("ride:%d", rideID)
	var ride models.Ride
	if err := s.cache.Get(ctx, cacheKey, &ride); err == nil {
		return &ride, nil
	}

	dbRide, err := s.repo.GetRideByID(ctx, rideID)
	if err != nil {
		return nil, err
	}

	_ = s.cache.Set(ctx, cacheKey, dbRide, 5*time.Minute)
	return dbRide, nil
}

func (s *Service) ListAvailableRides(ctx context.Context) ([]models.Ride, error) {
	// Try cache
	var rides []models.Ride
	if err := s.cache.Get(ctx, "rides:available", &rides); err == nil {
		return rides, nil
	}

	rides, err := s.repo.ListAvailableRides(ctx)
	if err != nil {
		return nil, err
	}

	_ = s.cache.Set(ctx, "rides:available", rides, 30*time.Second)
	return rides, nil
}

func (s *Service) ListUserRides(ctx context.Context, userID int, role string) ([]models.Ride, error) {
	return s.repo.ListUserRides(ctx, userID, role)
}

func (s *Service) AcceptRide(ctx context.Context, rideID, driverID int) (*models.Ride, error) {
	if err := s.repo.AcceptRide(ctx, rideID, driverID); err != nil {
		return nil, err
	}

	// Invalidate caches
	_ = s.cache.Delete(ctx, fmt.Sprintf("ride:%d", rideID))
	_ = s.cache.Delete(ctx, "rides:available")

	return s.repo.GetRideByID(ctx, rideID)
}

func (s *Service) UpdateStatus(ctx context.Context, rideID int, userID int, status string) (*models.Ride, error) {
	ride, err := s.repo.GetRideByID(ctx, rideID)
	if err != nil {
		return nil, err
	}

	if !isValidTransition(ride.Status, status) {
		return nil, errors.New("invalid status transition")
	}

	var fare *float64
	if status == "completed" {
		f := calculateFare(ride.PickupLat, ride.PickupLng, ride.DropoffLat, ride.DropoffLng)
		fare = &f
	}

	if err := s.repo.UpdateRideStatus(ctx, rideID, status, fare); err != nil {
		return nil, err
	}

	_ = s.cache.Delete(ctx, fmt.Sprintf("ride:%d", rideID))

	return s.repo.GetRideByID(ctx, rideID)
}

func isValidTransition(from, to string) bool {
	transitions := map[string][]string{
		"requested":   {"accepted", "cancelled"},
		"accepted":    {"in_progress", "cancelled"},
		"in_progress": {"completed", "cancelled"},
	}
	for _, valid := range transitions[from] {
		if valid == to {
			return true
		}
	}
	return false
}

// calculateFare estimates fare based on haversine distance
func calculateFare(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371 // Earth radius in km
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distKm := R * c

	// Base fare $2.50 + $1.50/km
	fare := 2.50 + distKm*1.50
	return math.Round(fare*100) / 100
}
