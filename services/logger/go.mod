module github.com/naruneph/go-micro/services/logger

go 1.25.1

require (
	github.com/go-chi/cors v1.2.2
	github.com/kelseyhightower/envconfig v1.4.0
	github.com/naruneph/go-micro/pkg/events v0.0.0-00010101000000-000000000000
	github.com/naruneph/go-micro/pkg/httputil v0.0.0-00010101000000-000000000000
	github.com/naruneph/go-micro/pkg/logger v0.0.0-00010101000000-000000000000
	github.com/naruneph/go-micro/pkg/validator v0.0.0-00010101000000-000000000000
	go.mongodb.org/mongo-driver v1.17.6
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/gabriel-vasile/mimetype v1.4.12 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.30.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/naruneph/go-micro/pkg/errors v0.0.0-00010101000000-000000000000 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/rabbitmq/amqp091-go v1.10.0 // indirect
	github.com/rogpeppe/go-internal v1.14.1 // indirect
	github.com/stretchr/objx v0.5.2 // indirect
	golang.org/x/sys v0.39.0 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

require (
	github.com/go-chi/chi/v5 v5.2.3
	github.com/golang/snappy v0.0.4 // indirect
	github.com/klauspost/compress v1.16.7 // indirect
	github.com/montanaflynn/stats v0.7.1 // indirect
	github.com/stretchr/testify v1.11.1
	github.com/xdg-go/pbkdf2 v1.0.0 // indirect
	github.com/xdg-go/scram v1.1.2 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	golang.org/x/crypto v0.46.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/text v0.32.0 // indirect
)

replace (
	github.com/naruneph/go-micro/api/authv1 => ../../api/auth/v1
	github.com/naruneph/go-micro/pkg/errors => ../../pkg/errors
	github.com/naruneph/go-micro/pkg/events => ../../pkg/events
	github.com/naruneph/go-micro/pkg/httputil => ../../pkg/httputil
	github.com/naruneph/go-micro/pkg/logger => ../../pkg/logger
	github.com/naruneph/go-micro/pkg/rabbitmq => ../../pkg/rabbitmq
	github.com/naruneph/go-micro/pkg/validator => ../../pkg/validator
)
