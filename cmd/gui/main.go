// Command gui is the desktop front end for phoenix-installer.
package main

import (
	"fmt"
	"os"

	"github.com/ArthurSimin/phoenix-installer/internal/gui"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
)

func main() {
	platform, err := model.Detect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "phoenix-installer-gui:", err)
		os.Exit(1)
	}
	if err := gui.Run(gui.Options{Platform: platform, Resolver: source.New()}); err != nil {
		fmt.Fprintln(os.Stderr, "phoenix-installer-gui:", err)
		os.Exit(1)
	}
}
