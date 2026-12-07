-- Job queue schema. Applied by jobs.Migrate; must be idempotent (IF NOT EXISTS).
-- Table names stay unqualified: search_path decides the schema.
--
-- TODO(Phase 2: "Job queue: schema + idempotent enqueue"): design it.
-- The Job struct in jobs.go lists the fields you need. Things to decide and
-- write down in docs/ARCHITECTURE.md:
--   * which column carries the uniqueness that makes Enqueue idempotent
--   * a CHECK constraint so status can only hold the four known values
--   * the partial index the Claim query needs for "pending and due"
--   * the partial index that finds running jobs with expired leases
--   * how you will keep this table small at 8.8M passages (hint: ~9K batch
--     jobs, not 8.8M passage jobs; and what happens to `done` rows later)

SELECT 1;
