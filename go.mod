module github.com/Tend-Stack/radio2-web

go 1.27.4

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/yuin/goldmark v1.8.7
	golang.org/x/net v0.63.0
)

require (
	github.com/Tend-Stack/radio2 v0.0.0
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/Tend-Stack/radio2 => ../spec
