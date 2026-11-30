module knova/backend/app

go 1.23

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/go-playground/validator/v10 v10.20.0
	knova/backend/infra v0.0.0
	knova/backend/modules/workspace v0.0.0
)

replace knova/backend/infra => ../infra

replace knova/backend/modules/workspace => ../modules/workspace
