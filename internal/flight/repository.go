package flight

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

type Repository interface {
	GetAirport(ctx context.Context, code string) (*Airport, error)
	GetFlight(ctx context.Context, id int64) (*Flight, error)
	ListFlights(ctx context.Context, f FlightFilter) ([]Flight, error)
	ListDepartures(ctx context.Context, code string) ([]Flight, error)
	ListArrivals(ctx context.Context, code string) ([]Flight, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// flightCols must match the column order scanFlight reads.
const flightCols = "id, from_code, to_code, airline, departure, arrival, price"

func scanFlight(row pgx.Row, f *Flight) error {
	return row.Scan(&f.ID, &f.FromCode, &f.ToCode, &f.Airline, &f.Departure, &f.Arrival, &f.Price)
}

func (r *PostgresRepository) queryFlights(ctx context.Context, sql string, args ...any) ([]Flight, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query flights: %w", err)
	}
	defer rows.Close()

	var flights []Flight
	for rows.Next() {
		var f Flight
		if err := scanFlight(rows, &f); err != nil {
			return nil, fmt.Errorf("scan flight: %w", err)
		}
		flights = append(flights, f)
	}
	return flights, rows.Err()
}

func (r *PostgresRepository) GetAirport(ctx context.Context, code string) (*Airport, error) {
	const sql = "SELECT code, name, city, country FROM airports WHERE code = $1"

	var a Airport
	err := r.pool.QueryRow(ctx, sql, code).Scan(&a.Code, &a.Name, &a.City, &a.Country)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get airport %q: %w", code, err)
	}
	return &a, nil
}

func (r *PostgresRepository) GetFlight(ctx context.Context, id int64) (*Flight, error) {
	const sql = "SELECT " + flightCols + " FROM flights WHERE id = $1"

	var f Flight
	err := scanFlight(r.pool.QueryRow(ctx, sql, id), &f)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get flight %d: %w", id, err)
	}
	return &f, nil
}

func (r *PostgresRepository) ListFlights(ctx context.Context, f FlightFilter) ([]Flight, error) {
	sql := "SELECT " + flightCols + " FROM flights"

	var conds []string
	var args []any
	if f.From != "" {
		args = append(args, f.From)
		conds = append(conds, fmt.Sprintf("from_code = $%d", len(args)))
	}
	if f.To != "" {
		args = append(args, f.To)
		conds = append(conds, fmt.Sprintf("to_code = $%d", len(args)))
	}
	if len(conds) > 0 {
		sql += " WHERE " + strings.Join(conds, " AND ")
	}
	sql += " ORDER BY departure"

	return r.queryFlights(ctx, sql, args...)
}

func (r *PostgresRepository) ListDepartures(ctx context.Context, code string) ([]Flight, error) {
	const sql = "SELECT " + flightCols + " FROM flights WHERE from_code = $1 ORDER BY departure"
	return r.queryFlights(ctx, sql, code)
}

func (r *PostgresRepository) ListArrivals(ctx context.Context, code string) ([]Flight, error) {
	const sql = "SELECT " + flightCols + " FROM flights WHERE to_code = $1 ORDER BY arrival"
	return r.queryFlights(ctx, sql, code)
}
