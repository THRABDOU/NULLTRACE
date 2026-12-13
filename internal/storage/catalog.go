package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"nulltrace/internal/app"
	"nulltrace/internal/inventory"
)

func (s *Store) Sites(ctx context.Context, limit, offset int) ([]app.SiteInfo, error) {
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	rows, e := s.db.QueryContext(ctx, "SELECT id,name,scopes FROM sites ORDER BY name,id LIMIT $1 OFFSET $2", limit, offset)
	if e != nil {
		return nil, app.ErrHistory
	}
	defer rows.Close()
	list := []app.SiteInfo{}
	for rows.Next() {
		var item app.SiteInfo
		var raw []byte
		if rows.Scan(&item.ID, &item.Name, &raw) != nil || json.Unmarshal(raw, &item.Scopes) != nil {
			return nil, app.ErrHistory
		}
		list = append(list, item)
	}
	if rows.Err() != nil {
		return nil, app.ErrHistory
	}
	return list, nil
}
func (s *Store) CreateSite(ctx context.Context, site inventory.Site) (string, error) {
	if site.Validate() != nil || len(site.Devices) != 0 {
		return "", inventory.ErrInvalid
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	id := app.UUID()
	b, _ := json.Marshal(site.Scopes)
	if _, e := s.db.ExecContext(ctx, "INSERT INTO sites(id,name,scopes) VALUES($1,$2,$3)", id, site.Name, b); e != nil {
		return "", app.ErrHistory
	}
	return id, nil
}
func (s *Store) Inventory(ctx context.Context, id string) (inventory.Site, error) {
	if !ValidID(id) {
		return inventory.Site{}, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return inventory.Site{}, app.ErrHistory
	}
	defer tx.Rollback()
	return readSite(ctx, tx, id, false)
}
func readSite(ctx context.Context, tx *sql.Tx, id string, lock bool) (inventory.Site, error) {
	var site inventory.Site
	var raw []byte
	q := "SELECT name,scopes FROM sites WHERE id=$1"
	if lock {
		q += " FOR UPDATE"
	}
	if tx.QueryRowContext(ctx, q, id).Scan(&site.Name, &raw) != nil || json.Unmarshal(raw, &site.Scopes) != nil {
		return inventory.Site{}, app.ErrHistory
	}
	rows, e := tx.QueryContext(ctx, "SELECT inventory_key,host(address),port,vendor,topology_name FROM devices WHERE site_id=$1 ORDER BY inventory_key LIMIT 257", id)
	if e != nil {
		return inventory.Site{}, app.ErrHistory
	}
	defer rows.Close()
	site.Devices = []inventory.Device{}
	for rows.Next() {
		var d inventory.Device
		if rows.Scan(&d.ID, &d.Address, &d.Port, &d.Vendor, &d.TopologyName) != nil {
			return inventory.Site{}, app.ErrHistory
		}
		site.Devices = append(site.Devices, d)
	}
	if rows.Err() != nil || site.Validate() != nil {
		return inventory.Site{}, app.ErrHistory
	}
	return site, nil
}
func (s *Store) AddDevice(ctx context.Context, id string, d inventory.Device) error {
	if !ValidID(id) {
		return app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return app.ErrHistory
	}
	defer tx.Rollback()
	v, e := readSite(ctx, tx, id, true)
	if e != nil {
		return e
	}
	if v.Add(d) != nil {
		return inventory.ErrInvalid
	}
	if _, e = tx.ExecContext(ctx, "INSERT INTO devices(id,site_id,inventory_key,address,port,vendor,topology_name) VALUES($1,$2,$3,$4,$5,$6,$7)", app.UUID(), id, d.ID, d.Address, d.Port, d.Vendor, d.TopologyName); e != nil || tx.Commit() != nil {
		return app.ErrHistory
	}
	return nil
}
func (s *Store) Jobs(ctx context.Context, site string, limit, offset int) ([]app.JobInfo, error) {
	if !ValidID(site) || limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	rows, e := s.db.QueryContext(ctx, "SELECT id,job_type,status,created_at,source_kind FROM collection_jobs WHERE site_id=$1 ORDER BY created_at DESC,id LIMIT $2 OFFSET $3", site, limit, offset)
	if e != nil {
		return nil, app.ErrHistory
	}
	defer rows.Close()
	result := []app.JobInfo{}
	for rows.Next() {
		var v app.JobInfo
		if rows.Scan(&v.ID, &v.Kind, &v.Status, &v.CreatedAt, &v.Source) != nil {
			return nil, app.ErrHistory
		}
		result = append(result, v)
	}
	if rows.Err() != nil {
		return nil, app.ErrHistory
	}
	return result, nil
}
