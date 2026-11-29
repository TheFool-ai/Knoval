module knova/backend/tests

go 1.23

require (
	github.com/jackc/pgx/v5 v5.7.2
	knova/backend/infra v0.0.0
	knova/backend/modules/workspace v0.0.0
)

replace knova/backend/infra => ../infra

replace knova/backend/modules/workspace => ../modules/workspace
