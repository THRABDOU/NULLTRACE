BEGIN;
DELETE FROM collection_jobs WHERE job_type='audit';
ALTER TABLE collection_jobs DROP COLUMN source_job;
ALTER TABLE collection_jobs DROP CONSTRAINT collection_jobs_job_type_check;
ALTER TABLE collection_jobs ADD CHECK(job_type IN ('legacy','collection','discovery'));
COMMIT;
