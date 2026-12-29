module github.com/neurophant/succubus/tools/tokencheck

// The version of Go the product is written for.
go 1.26.0

require (
	github.com/neurophant/succubus v0.0.0-00010101000000-000000000000
	github.com/pkoukk/tiktoken-go v0.1.8
	golang.org/x/sync v0.25.0
)

require (
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/google/uuid v1.3.0 // indirect
	github.com/jaswdr/faker/v2 v2.10.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

// The tool reads the generator of the product from the tree it stands in.
replace github.com/neurophant/succubus => ../..
