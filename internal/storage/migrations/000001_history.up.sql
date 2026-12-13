BEGIN;
CREATE TABLE sites (
 id uuid PRIMARY KEY, name text NOT NULL UNIQUE, scopes jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE devices (
 id uuid PRIMARY KEY, site_id uuid NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
 inventory_key text NOT NULL, address inet NOT NULL, port integer NOT NULL CHECK(port BETWEEN 1 AND 65535), vendor text NOT NULL,
 UNIQUE(site_id,inventory_key), UNIQUE(site_id,address), UNIQUE(site_id,id)
);
CREATE TABLE collection_jobs (
 id uuid PRIMARY KEY, site_id uuid NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
 status text NOT NULL CHECK(status IN ('completed','partial','failed','canceled','interrupted')),
 created_at timestamptz NOT NULL, source_kind text NOT NULL CHECK(source_kind IN ('live_ssh','synthetic_fixture')),
 report jsonb NOT NULL, UNIQUE(site_id,id)
);
CREATE TABLE collections (
 id uuid PRIMARY KEY, site_id uuid NOT NULL, job_id uuid NOT NULL, device_id uuid NOT NULL,
 FOREIGN KEY(site_id,job_id) REFERENCES collection_jobs(site_id,id) ON DELETE CASCADE,
 FOREIGN KEY(site_id,device_id) REFERENCES devices(site_id,id), UNIQUE(site_id,id), UNIQUE(job_id,device_id)
);
CREATE TABLE observations (
 id uuid PRIMARY KEY, site_id uuid NOT NULL, collection_id uuid NOT NULL,
 kind text NOT NULL, payload jsonb NOT NULL,
 FOREIGN KEY(site_id,collection_id) REFERENCES collections(site_id,id) ON DELETE CASCADE,
 UNIQUE(collection_id,kind)
);
CREATE TABLE snapshots (
 id uuid PRIMARY KEY, site_id uuid NOT NULL, collection_id uuid NOT NULL, device_id uuid NOT NULL,
 observed_at timestamptz NOT NULL, complete boolean NOT NULL, payload jsonb NOT NULL,
 baseline text NOT NULL DEFAULT '',
 CHECK(baseline='' OR complete),
 FOREIGN KEY(site_id,collection_id) REFERENCES collections(site_id,id) ON DELETE CASCADE,
 FOREIGN KEY(site_id,device_id) REFERENCES devices(site_id,id)
);
CREATE UNIQUE INDEX one_device_baseline ON snapshots(site_id,device_id) WHERE baseline<>'';
CREATE INDEX snapshot_history ON snapshots(site_id,observed_at DESC,id);
CREATE INDEX job_history ON collection_jobs(site_id,created_at DESC,id);
CREATE TABLE findings (
 id uuid PRIMARY KEY, site_id uuid NOT NULL, job_id uuid NOT NULL, rule_id text NOT NULL, outcome text NOT NULL CHECK(outcome IN ('PASS','FAIL','UNKNOWN','EXCEPTED')), payload jsonb NOT NULL,
 FOREIGN KEY(site_id,job_id) REFERENCES collection_jobs(site_id,id) ON DELETE CASCADE
);
COMMIT;
