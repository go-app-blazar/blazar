module github.com/go-app-blazar/blazar

go 1.26.2

require (
	github.com/alexflint/go-arg v1.6.1
	github.com/go-app-blazar/appvalue v0.1.4
	github.com/go-app-blazar/fontawesome-font v0.1.0
	github.com/go-app-blazar/heroicons-font v0.1.3
	github.com/go-app-blazar/lucide-font v0.1.1
	github.com/go-app-blazar/router v0.1.2
	github.com/go-app-blazar/tabler-font v0.1.2
	github.com/joho/godotenv v1.5.1
	github.com/lmittmann/tint v1.2.1
	github.com/mattn/go-isatty v0.0.24
	github.com/maxence-charriere/go-app/v11 v11.1.5
	github.com/stretchr/testify v1.12.1
	github.com/tekkamanendless/httprequest v0.1.1
	golang.org/x/text v0.43.0
)

require (
	github.com/alexflint/go-scalar v1.2.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.31.0 // indirect
)

replace github.com/maxence-charriere/go-app/v11 => github.com/tekkamanendless/fork-of-maxence-charriere-go-app/v11 v11.0.0-20261117190221-c2d33e0d7417

//replace github.com/maxence-charriere/go-app/v11 => ../../tekkamanendless/fork-of-maxence-charriere-go-app
//replace github.com/go-app-blazar/router => ../router
