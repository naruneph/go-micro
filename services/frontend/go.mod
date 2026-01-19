module github.com/naruneph/go-micro/services/frontend

go 1.25.1

require (
	github.com/go-chi/chi/v5 v5.2.3
	github.com/kelseyhightower/envconfig v1.4.0
	github.com/naruneph/go-micro/pkg/logger v0.0.0-00010101000000-000000000000
)

replace github.com/naruneph/go-micro/pkg/logger => ../../pkg/logger
