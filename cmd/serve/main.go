// Command serve runs the plugin as a file of its own, on the descriptors core hands it.
package main

import (
	file "github.com/opencharly/plugin-file"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(file.NewServer()) }
