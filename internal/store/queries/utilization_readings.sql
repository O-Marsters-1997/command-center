-- name: LatestReadingsFull :many
SELECT DISTINCT ON ("window") "window", at, utilization, resets_at
FROM utilization_readings
ORDER BY "window", at DESC;
