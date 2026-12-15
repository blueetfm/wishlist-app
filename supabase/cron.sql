-- Scheduled jobs that run inside Supabase (pg_cron), not in the Go backend.
--
-- This file is a copy for reference: the jobs live in the database, so
-- running this file again re-creates them. Enable pg_cron first
-- (Dashboard → Integrations → Cron, or Database → Extensions → pg_cron).
-- Schedules are in UTC.
--
-- Check jobs:  SELECT jobid, jobname, schedule, active FROM cron.job;
-- Check runs:  SELECT status, return_message, start_time FROM cron.job_run_details
--              ORDER BY start_time DESC LIMIT 5;

-- Delete idempotency keys older than 24 hours, every hour on the hour.
-- Retries only happen within seconds or minutes of the original request, so
-- a key older than a day is never needed again; this keeps the
-- idempotency_keys table from growing forever.
-- (Replaces the hourly Go goroutine that used to run in cmd/api/main.go.)
SELECT cron.unschedule('delete-expired-idempotency-keys')
WHERE EXISTS (SELECT 1 FROM cron.job WHERE jobname = 'delete-expired-idempotency-keys');

SELECT cron.schedule(
  'delete-expired-idempotency-keys',
  '0 * * * *',
  $$ DELETE FROM public.idempotency_keys
     WHERE created_at < now() - interval '24 hours' $$
);
