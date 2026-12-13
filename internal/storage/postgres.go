// Package storage implements site-scoped history using PostgreSQL and pgx.
package storage

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ db *sql.DB }

var _ app.History = (*Store)(nil)
var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func ValidID(id string) bool { return uuidPattern.MatchString(id) }

// Phase 3 supports numeric loopback database URLs only. Do not inherit service,
// host or password defaults from PostgreSQL environment configuration.
func connection(dsn string) (*pgx.ConnConfig, error) {
	// pgx service settings can override an explicit URL. Refuse ambient PG*
	// configuration rather than changing the process environment.
	for _, entry := range os.Environ() {
		if strings.HasPrefix(strings.ToUpper(entry), "PG") {
			return nil, app.ErrHistory
		}
	}
	u, e := url.Parse(dsn)
	if e != nil || u.Scheme != "postgres" || u.User == nil || u.User.Username() == "" || len(u.Path) < 2 || u.Fragment != "" {
		return nil, app.ErrHistory
	}
	a, e := netip.ParseAddr(u.Hostname())
	if e != nil || !a.IsLoopback() {
		return nil, app.ErrHistory
	}
	for k := range u.Query() {
		if k != "sslmode" {
			return nil, app.ErrHistory
		}
	}
	mode := u.Query().Get("sslmode")
	if len(u.Query()["sslmode"]) != 1 {
		return nil, app.ErrHistory
	}
	if mode != "disable" && mode != "verify-full" {
		return nil, app.ErrHistory
	}
	if password, ok := u.User.Password(); !ok || password == "" {
		return nil, app.ErrHistory
	}
	c, e := pgx.ParseConfig(dsn)
	if e != nil {
		return nil, app.ErrHistory
	}
	c.Fallbacks = nil
	c.ConnectTimeout = 5 * time.Second
	c.RuntimeParams = map[string]string{"statement_timeout": "10000", "lock_timeout": "5000", "timezone": "UTC", "application_name": "nulltrace"}
	return c, nil
}
func Open(ctx context.Context, dsn string) (*Store, error) {
	c, e := connection(dsn)
	if e != nil {
		return nil, e
	}
	db := stdlib.OpenDB(*c)
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if db.PingContext(ctx) != nil {
		db.Close()
		return nil, app.ErrHistory
	}
	return &Store{db: db}, nil
}
func (s *Store) Close() error { return s.db.Close() }

// Migrate uses a dedicated connection pool because migrate.Close owns its DB.
func Migrate(ctx context.Context, dsn string) error {
	s, e := Open(ctx, dsn)
	if e != nil {
		return e
	}
	defer s.Close()
	src, e := iofs.New(migrations, "migrations")
	if e != nil {
		return app.ErrHistory
	}
	driver, e := migratepgx.WithInstance(s.db, &migratepgx.Config{StatementTimeout: 10 * time.Second})
	if e != nil {
		src.Close()
		return app.ErrHistory
	}
	m, e := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if e != nil {
		driver.Close()
		src.Close()
		return app.ErrHistory
	}
	defer m.Close()
	m.LockTimeout = 5 * time.Second
	if e = m.Up(); e != nil && !errors.Is(e, migrate.ErrNoChange) {
		return app.ErrHistory
	}
	return nil
}
func bound(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 15*time.Second)
}
func (s *Store) ImportSite(ctx context.Context, v inventory.Site) (string, error) {
	if v.Validate() != nil {
		return "", app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return "", app.ErrHistory
	}
	defer tx.Rollback()
	id := app.UUID()
	scopes, _ := json.Marshal(v.Scopes)
	// Reimport must match scopes; changing authorization requires a new site.
	e = tx.QueryRowContext(ctx, `INSERT INTO sites(id,name,scopes) VALUES($1,$2,$3) ON CONFLICT(name) DO UPDATE SET name=EXCLUDED.name WHERE sites.scopes=EXCLUDED.scopes RETURNING id`, id, v.Name, scopes).Scan(&id)
	if e != nil {
		return "", app.ErrHistory
	}
	for _, d := range v.Devices {
		var saved string
		e = tx.QueryRowContext(ctx, `INSERT INTO devices(id,site_id,inventory_key,address,port,vendor,topology_name) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(site_id,inventory_key) DO UPDATE SET vendor=EXCLUDED.vendor,topology_name=EXCLUDED.topology_name WHERE devices.address=EXCLUDED.address AND devices.port=EXCLUDED.port AND (devices.vendor=EXCLUDED.vendor OR (devices.vendor='unverified' AND EXCLUDED.vendor='cisco-ios')) RETURNING id`, app.UUID(), id, d.ID, d.Address, d.Port, d.Vendor, d.TopologyName).Scan(&saved)
		if e != nil {
			return "", app.ErrHistory
		}
	}
	if tx.Commit() != nil {
		return "", app.ErrHistory
	}
	return id, nil
}
func (s *Store) Save(ctx context.Context, site string, r app.Report) (string, error) {
	return s.save(ctx, site, r, "", nil)
}
func (s *Store) save(ctx context.Context, site string, r app.Report, executionID string, conn *sql.Conn) (string, error) {
	if !ValidID(site) {
		return "", app.ErrHistory
	}
	if e := app.ValidateStoredReport(r); e != nil {
		return "", e
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	var tx *sql.Tx
	var e error
	if conn != nil {
		tx, e = conn.BeginTx(ctx, nil)
	} else {
		tx, e = s.db.BeginTx(ctx, nil)
	}
	if e != nil {
		return "", app.ErrHistory
	}
	defer tx.Rollback()
	id := app.UUID()
	status := "partial"
	if r.Complete {
		status = "completed"
	}
	if r.CollectionStatus == "complete" {
		status = "completed"
	} else if r.CollectionStatus == "failed" {
		status = "failed"
	}
	if r.CollectionStatus == "canceled" {
		status = "canceled"
	}
	payload, _ := json.Marshal(r)
	var kind string
	if executionID != "" {
		id = executionID
		e = tx.QueryRowContext(ctx, `UPDATE collection_jobs SET status=CASE WHEN cancel_requested THEN 'canceled' ELSE $3 END,report=$4,finished_at=now() WHERE site_id=$1 AND id=$2 AND status='running' AND job_type IN ('collection','audit') AND source_kind=$5 RETURNING job_type`, site, id, status, payload, r.SourceKind).Scan(&kind)
	} else {
		_, e = tx.ExecContext(ctx, `INSERT INTO collection_jobs(id,site_id,status,created_at,source_kind,report) VALUES($1,$2,$3,$4,$5,$6)`, id, site, status, time.Now().UTC(), r.SourceKind, payload)
	}
	if e != nil {
		return "", app.ErrHistory
	}
	for _, d := range r.Devices {
		if kind == "audit" {
			break
		}
		var device string
		if e = tx.QueryRowContext(ctx, `SELECT id FROM devices WHERE site_id=$1 AND inventory_key=$2`, site, d.ID).Scan(&device); e != nil {
			return "", app.ErrHistory
		}
		collection := app.UUID()
		if _, e = tx.ExecContext(ctx, `INSERT INTO collections(id,site_id,job_id,device_id) VALUES($1,$2,$3,$4)`, collection, site, id, device); e != nil {
			return "", app.ErrHistory
		}
		for kind, o := range map[string]domain.Observation{"trunks": d.Trunks, "neighbors": d.NeighborObservation} {
			b, _ := json.Marshal(o)
			if _, e = tx.ExecContext(ctx, `INSERT INTO observations(id,site_id,collection_id,kind,payload) VALUES($1,$2,$3,$4,$5)`, app.UUID(), site, collection, kind, b); e != nil {
				return "", app.ErrHistory
			}
		}
		snap := domain.NewSnapshot(d)
		snap.ID = app.UUID()
		snap.DeviceID = device
		b, _ := json.Marshal(snap)
		if _, e = tx.ExecContext(ctx, `INSERT INTO snapshots(id,site_id,collection_id,device_id,observed_at,complete,payload) VALUES($1,$2,$3,$4,$5,$6,$7)`, snap.ID, site, collection, device, snap.ObservedAt, snap.Complete, b); e != nil {
			return "", app.ErrHistory
		}
	}
	for _, f := range r.Findings {
		b, _ := json.Marshal(f)
		if _, e = tx.ExecContext(ctx, `INSERT INTO findings(id,site_id,job_id,rule_id,outcome,payload) VALUES($1,$2,$3,$4,$5,$6)`, app.UUID(), site, id, f.RuleID, f.Outcome, b); e != nil {
			return "", app.ErrHistory
		}
	}
	if tx.Commit() != nil {
		return "", app.ErrHistory
	}
	return id, nil
}
func (s *Store) Job(ctx context.Context, site, id string) (app.SavedJob, error) {
	var j app.SavedJob
	if !ValidID(site) || !ValidID(id) {
		return j, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	var b []byte
	e := s.db.QueryRowContext(ctx, `SELECT id,site_id,created_at,status,report FROM collection_jobs WHERE site_id=$1 AND id=$2`, site, id).Scan(&j.ID, &j.SiteID, &j.CreatedAt, &j.Status, &b)
	if e != nil || json.Unmarshal(b, &j.Report) != nil {
		return app.SavedJob{}, app.ErrHistory
	}
	return j, nil
}
func (s *Store) Snapshots(ctx context.Context, site string, limit, offset int) ([]domain.Snapshot, error) {
	if !ValidID(site) || limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	rows, e := s.db.QueryContext(ctx, `SELECT payload,baseline FROM snapshots WHERE site_id=$1 ORDER BY observed_at DESC,id LIMIT $2 OFFSET $3`, site, limit, offset)
	if e != nil {
		return nil, app.ErrHistory
	}
	defer rows.Close()
	result := []domain.Snapshot{}
	for rows.Next() {
		var b []byte
		var label string
		var v domain.Snapshot
		if rows.Scan(&b, &label) != nil || json.Unmarshal(b, &v) != nil {
			return nil, app.ErrHistory
		}
		v.Baseline = label
		result = append(result, v)
	}
	if rows.Err() != nil {
		return nil, app.ErrHistory
	}
	return result, nil
}
func (s *Store) Snapshot(ctx context.Context, site, id string) (domain.Snapshot, error) {
	var v domain.Snapshot
	if !ValidID(site) || !ValidID(id) {
		return v, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	var b []byte
	var label string
	if s.db.QueryRowContext(ctx, `SELECT payload,baseline FROM snapshots WHERE site_id=$1 AND id=$2`, site, id).Scan(&b, &label) != nil || json.Unmarshal(b, &v) != nil {
		return v, app.ErrHistory
	}
	v.Baseline = label
	return v, nil
}
func (s *Store) Baseline(ctx context.Context, site, id, label string) error {
	if !ValidID(site) || !ValidID(id) || !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 _-]{0,63}$`).MatchString(label) {
		return app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return app.ErrHistory
	}
	defer tx.Rollback()
	// Site lock serializes concurrent approvals and deletions.
	var locked string
	if tx.QueryRowContext(ctx, `SELECT id FROM sites WHERE id=$1 FOR UPDATE`, site).Scan(&locked) != nil {
		return app.ErrHistory
	}
	var device string
	if tx.QueryRowContext(ctx, `SELECT device_id FROM snapshots WHERE site_id=$1 AND id=$2 AND complete`, site, id).Scan(&device) != nil {
		return app.ErrHistory
	}
	if _, e = tx.ExecContext(ctx, `UPDATE snapshots SET baseline='' WHERE site_id=$1 AND device_id=$2`, site, device); e != nil {
		return app.ErrHistory
	}
	if _, e = tx.ExecContext(ctx, `UPDATE snapshots SET baseline=$3 WHERE site_id=$1 AND id=$2`, site, id, label); e != nil {
		return app.ErrHistory
	}
	if tx.Commit() != nil {
		return app.ErrHistory
	}
	return nil
}
func (s *Store) DeleteJob(ctx context.Context, site, id string) error {
	if !ValidID(site) || !ValidID(id) {
		return app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return app.ErrHistory
	}
	defer tx.Rollback()
	var locked string
	if tx.QueryRowContext(ctx, `SELECT id FROM sites WHERE id=$1 FOR UPDATE`, site).Scan(&locked) != nil {
		return app.ErrHistory
	}
	result, e := tx.ExecContext(ctx, `DELETE FROM collection_jobs j WHERE site_id=$1 AND id=$2 AND status NOT IN ('queued','running')
 AND NOT EXISTS(SELECT 1 FROM collection_jobs child WHERE child.site_id=j.site_id AND child.source_job=j.id AND child.status IN ('queued','running'))
 AND NOT EXISTS(SELECT 1 FROM snapshots s JOIN collections c ON c.id=s.collection_id WHERE c.job_id=j.id AND s.baseline<>'')`, site, id)
	if e != nil {
		return app.ErrHistory
	}
	n, e := result.RowsAffected()
	if e != nil || n != 1 {
		return app.ErrHistory
	}
	if tx.Commit() != nil {
		return app.ErrHistory
	}
	return nil
}

// TestDatabaseURL prevents accidental use of an ordinary development database.
func TestDatabaseURL(dsn string) bool {
	c, e := connection(dsn)
	return e == nil && strings.HasSuffix(c.Database, "_test")
}
