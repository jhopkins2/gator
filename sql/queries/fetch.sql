-- refactor this query to use Now()
-- name: MarkFeedFetched :exec
UPDATE feeds SET 
	updated_at = $1,
	last_fetched_at = $2
WHERE
	id = $3;


-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC NULLS FIRST LIMIT 1;
