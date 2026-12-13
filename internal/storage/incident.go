package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"nulltrace/internal/app"
)

func (s *Store) Investigate(ctx context.Context, site string, in app.Incident) (string, app.Investigation, error) {
	var empty app.Investigation
	j, e := s.Job(ctx, site, in.Job)
	if e != nil {
		return "", empty, e
	}
	var probe *app.ExecutionState
	if in.ProbeJob != "" {
		v, e := s.Execution(ctx, site, in.ProbeJob)
		if e != nil {
			return "", empty, e
		}
		probe = &v
	}
	result, e := app.Investigate(ctx, in, j, probe)
	if e != nil {
		return "", empty, e
	}
	var b bytes.Buffer
	if result.Write(&b) != nil {
		return "", empty, app.ErrIncident
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	id := app.UUID()
	_, e = s.db.ExecContext(ctx, `INSERT INTO incidents(id,site_id,job_id,kind,reported_start,assessment) VALUES($1,$2,$3,$4,$5,$6)`, id, site, j.ID, in.Type, in.Start.UTC(), b.Bytes())
	if e != nil {
		return "", empty, app.ErrHistory
	}
	return id, result, nil
}
func (s *Store) Incident(ctx context.Context, site, id string) (app.Investigation, error) {
	var result app.Investigation
	var b []byte
	if !ValidID(site) || !ValidID(id) {
		return result, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	if s.db.QueryRowContext(ctx, `SELECT assessment FROM incidents WHERE site_id=$1 AND id=$2`, site, id).Scan(&b) != nil || json.Unmarshal(b, &result) != nil {
		return app.Investigation{}, app.ErrHistory
	}
	return result, nil
}
