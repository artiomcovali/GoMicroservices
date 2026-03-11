package ride

import (
	"context"
	"fmt"

	"github.com/artiomcovali/rideshare/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRide(ctx context.Context, ride *models.Ride) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO rides (rider_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng, status)
		 VALUES ($1, $2, $3, $4, $5, 'requested')
		 RETURNING id, status, created_at`,
		ride.RiderID, ride.PickupLat, ride.PickupLng, ride.DropoffLat, ride.DropoffLng,
	).Scan(&ride.ID, &ride.Status, &ride.CreatedAt)
	if err != nil {
		return fmt.Errorf("create ride: %w", err)
	}
	return nil
}

func (r *Repository) GetRideByID(ctx context.Context, id int) (*models.Ride, error) {
	ride := &models.Ride{}
	err := r.db.QueryRow(ctx,
		`SELECT id, rider_id, driver_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
		        status, fare, created_at, completed_at
		 FROM rides WHERE id = $1`,
		id,
	).Scan(&ride.ID, &ride.RiderID, &ride.DriverID, &ride.PickupLat, &ride.PickupLng,
		&ride.DropoffLat, &ride.DropoffLng, &ride.Status, &ride.Fare, &ride.CreatedAt, &ride.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("get ride: %w", err)
	}
	return ride, nil
}

func (r *Repository) ListAvailableRides(ctx context.Context) ([]models.Ride, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, rider_id, driver_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
		        status, fare, created_at, completed_at
		 FROM rides WHERE status = 'requested'
		 ORDER BY created_at DESC LIMIT 50`,
	)
	if err != nil {
		return nil, fmt.Errorf("list available rides: %w", err)
	}
	defer rows.Close()

	var rides []models.Ride
	for rows.Next() {
		var ride models.Ride
		if err := rows.Scan(&ride.ID, &ride.RiderID, &ride.DriverID, &ride.PickupLat, &ride.PickupLng,
			&ride.DropoffLat, &ride.DropoffLng, &ride.Status, &ride.Fare, &ride.CreatedAt, &ride.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan ride: %w", err)
		}
		rides = append(rides, ride)
	}
	return rides, nil
}

func (r *Repository) ListUserRides(ctx context.Context, userID int, role string) ([]models.Ride, error) {
	var query string
	if role == "driver" {
		query = `SELECT id, rider_id, driver_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
		                status, fare, created_at, completed_at
		         FROM rides WHERE driver_id = $1 ORDER BY created_at DESC LIMIT 50`
	} else {
		query = `SELECT id, rider_id, driver_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
		                status, fare, created_at, completed_at
		         FROM rides WHERE rider_id = $1 ORDER BY created_at DESC LIMIT 50`
	}

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list user rides: %w", err)
	}
	defer rows.Close()

	var rides []models.Ride
	for rows.Next() {
		var ride models.Ride
		if err := rows.Scan(&ride.ID, &ride.RiderID, &ride.DriverID, &ride.PickupLat, &ride.PickupLng,
			&ride.DropoffLat, &ride.DropoffLng, &ride.Status, &ride.Fare, &ride.CreatedAt, &ride.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan ride: %w", err)
		}
		rides = append(rides, ride)
	}
	return rides, nil
}

func (r *Repository) AcceptRide(ctx context.Context, rideID, driverID int) error {
	result, err := r.db.Exec(ctx,
		`UPDATE rides SET driver_id = $1, status = 'accepted'
		 WHERE id = $2 AND status = 'requested'`,
		driverID, rideID,
	)
	if err != nil {
		return fmt.Errorf("accept ride: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("ride not available for acceptance")
	}
	return nil
}

func (r *Repository) UpdateRideStatus(ctx context.Context, rideID int, status string, fare *float64) error {
	if status == "completed" {
		_, err := r.db.Exec(ctx,
			`UPDATE rides SET status = $1, fare = $2, completed_at = NOW() WHERE id = $3`,
			status, fare, rideID,
		)
		return err
	}
	_, err := r.db.Exec(ctx,
		`UPDATE rides SET status = $1 WHERE id = $2`,
		status, rideID,
	)
	return err
}
