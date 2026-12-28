module github.com/mira-lake/mila-ui/cmd/gallery

go 1.27.3

require (
	github.com/egoist/mygo v1.0.0-beta.17
	github.com/mira-lake/mila-ui v0.0.0
	github.com/mira-lake/mila-ui/internal/gallery v0.0.0
	github.com/mira-lake/mila-ui/internal/galleryfont v0.0.0
)

require (
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/sergi/go-diff v1.4.0 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace github.com/mira-lake/mila-ui => ../..

replace github.com/mira-lake/mila-ui/internal/gallery => ../../internal/gallery

replace github.com/mira-lake/mila-ui/internal/galleryfont => ../../internal/galleryfont
