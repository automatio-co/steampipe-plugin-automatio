package main

import (
	"github.com/automatio-co/steampipe-plugin-automatio/automatio"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{PluginFunc: automatio.Plugin})
}
