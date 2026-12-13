BEGIN;
ALTER TABLE collection_jobs DROP CONSTRAINT collection_jobs_job_type_check;
ALTER TABLE collection_jobs ADD CHECK(job_type IN ('legacy','collection','discovery','audit'));
ALTER TABLE collection_jobs ADD COLUMN source_job uuid;
ALTER TABLE collection_jobs ADD FOREIGN KEY(site_id,source_job) REFERENCES collection_jobs(site_id,id) ON DELETE CASCADE;
CREATE INDEX derived_audits ON collection_jobs(site_id,source_job) WHERE source_job IS NOT NULL;
COMMIT;
