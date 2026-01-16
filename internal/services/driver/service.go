package driver

import (
	"sync"
	"time"

	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMatchRadiusKm   = 5.0
	defaultOfferTimeoutSec = 30
	defaultSpeedKmh        = 30.0
	locationRateLimit      = 3 * time.Second
	driverEarningsRate     = 0.8
)

type DriverService struct {
	db                *pgxpool.Pool
	queries           *sqlc.Queries
	mqClient          *mq.Client

	offerMu sync.Mutex
}

func NewDriverService(db *pgxpool.Pool, queries *sqlc.Queries, mqClient *mq.Client) *DriverService {
	return &DriverService{
		db:                db,
		queries:           queries,
		mqClient:          mqClient,
	}
}
