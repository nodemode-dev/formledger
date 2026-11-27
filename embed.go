package formledger

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var dist embed.FS

func Dist() fs.FS {
	sub, err := fs.Sub(dist, "web/dist")
	if err != nil {
		panic(err)
	}
	return sub
}
