-- name: MarkFeedFetched :exec
UPDATE feeds SET 
	updated_at = NOW(),
	last_fetched_at = NOW()
WHERE
	id = $1;


-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC NULLS FIRST LIMIT 1;
