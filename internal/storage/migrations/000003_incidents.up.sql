CREATE TABLE incidents (
 id uuid PRIMARY KEY,
 site_id uuid NOT NULL,
 job_id uuid NOT NULL,
 kind text NOT NULL CHECK(kind IN ('connectivity-failure','slow-network')),
 reported_start timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 assessment jsonb NOT NULL,
 FOREIGN KEY(site_id,job_id) REFERENCES collection_jobs(site_id,id) ON DELETE CASCADE
);
CREATE INDEX incident_job ON incidents(site_id,job_id);
