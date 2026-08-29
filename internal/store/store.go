package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/model"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/schema"
)

var ErrNotFound = errors.New("record not found")

type ListFilter struct {
	Model        string
	SerialNumber string
	Date         string
	DateFrom     string
	DateTo       string
	Limit        int
	Offset       int
}

type Store struct {
	db      *sql.DB
	dialect schema.Dialect
}

func New(db *sql.DB, dialect schema.Dialect) *Store {
	return &Store{db: db, dialect: dialect}
}

func (s *Store) Insert(ctx context.Context, rec model.DriveRecord) (int64, error) {
	query := fmt.Sprintf(
		"INSERT INTO drive_stats (%s) VALUES (%s) RETURNING id",
		schema.InsertColumnList(),
		schema.InsertPlaceholders(s.dialect),
	)

	var id int64
	err := s.db.QueryRowContext(ctx, query, rec.InsertArgs()...).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, fmt.Errorf("duplicate record for date and serial_number: %w", err)
		}
		return 0, err
	}
	return id, nil
}

func (s *Store) GetByID(ctx context.Context, id int64) (model.DriveRecord, error) {
	query := fmt.Sprintf("SELECT %s FROM drive_stats WHERE id = %s", schema.SelectColumnList(), s.placeholder(1))
	row := s.db.QueryRowContext(ctx, query, id)
	rec, err := scanRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.DriveRecord{}, ErrNotFound
	}
	return rec, err
}

func (s *Store) List(ctx context.Context, filter ListFilter) ([]model.DriveRecord, error) {
	var (
		clauses []string
		args    []any
	)
	add := func(clause string, value any) {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf(clause, s.placeholder(len(args))))
	}

	if filter.Model != "" {
		add("model = %s", filter.Model)
	}
	if filter.SerialNumber != "" {
		add("serial_number = %s", filter.SerialNumber)
	}
	if filter.Date != "" {
		add("date = %s", filter.Date)
	}
	if filter.DateFrom != "" {
		add("date >= %s", filter.DateFrom)
	}
	if filter.DateTo != "" {
		add("date <= %s", filter.DateTo)
	}

	query := fmt.Sprintf("SELECT %s FROM drive_stats", schema.SelectColumnList())
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY id"

	args = append(args, filter.Limit, filter.Offset)
	query += fmt.Sprintf(" LIMIT %s OFFSET %s", s.placeholder(len(args)-1), s.placeholder(len(args)))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.DriveRecord
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

func (s *Store) FailureRatesByModel(ctx context.Context) ([]model.FailureRateByModel, error) {
	avgExpr := "AVG(CAST(failure AS DOUBLE PRECISION))"
	if s.dialect == schema.DialectDuckDB {
		avgExpr = "AVG(CAST(failure AS DOUBLE))"
	}
	query := fmt.Sprintf(`
SELECT model,
       %s AS avg_failure_rate,
       COUNT(*) AS sample_count
FROM drive_stats
GROUP BY model
ORDER BY model`, avgExpr)

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.FailureRateByModel
	for rows.Next() {
		var item model.FailureRateByModel
		if err := rows.Scan(&item.Model, &item.AvgFailureRate, &item.SampleCount); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) placeholder(n int) string {
	if s.dialect == schema.DialectPostgres {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRecord(row rowScanner) (model.DriveRecord, error) {
	dest := make([]any, len(schema.DataColumns)+1)
	var (
		id            int64
		date          time.Time
		serialNumber  string
		modelName     string
		capacityBytes int64
		failure       int64
	)
	dest[0] = &id
	dest[1] = &date
	dest[2] = &serialNumber
	dest[3] = &modelName
	dest[4] = &capacityBytes
	dest[5] = &failure

	smartNulls := make([]sql.NullInt64, len(schema.SmartColumns))
	for i := range schema.SmartColumns {
		dest[i+6] = &smartNulls[i]
	}

	if err := row.Scan(dest...); err != nil {
		return model.DriveRecord{}, err
	}

	rec := model.DriveRecord{
		ID:            id,
		Date:          date,
		SerialNumber:  serialNumber,
		Model:         modelName,
		CapacityBytes: capacityBytes,
		Failure:       int(failure),
		Smart:         make(map[string]*int64, len(schema.SmartColumns)),
	}
	for i, col := range schema.SmartColumns {
		if smartNulls[i].Valid {
			v := smartNulls[i].Int64
			rec.Smart[col] = &v
		}
	}
	return rec, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}
