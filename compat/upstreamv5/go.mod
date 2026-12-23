module github.com/micro-community/micro/v6/compat/upstreamv5

go 1.26.0

require (
	github.com/micro-community/micro/v6 v6.0.0
	github.com/micro/micro/v5 v5.0.0
)

require (
	github.com/google/uuid v1.6.0 // indirect
	github.com/miekg/dns v1.1.55 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/micro-community/micro/v6 => ../..
