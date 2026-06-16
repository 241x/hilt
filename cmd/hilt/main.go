// @title           Hilt API
// @version         1.0
// @description     Terminal toolset API.
// @host            localhost
// @BasePath        /

package main

import (
	_ "github.com/241x/hilt/docs"
	"github.com/241x/hilt/internal/cmd"
)

func main() {
	cmd.Execute()
}
